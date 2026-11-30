
package main

import (
    "context"
    "errors"
    "log"
    "net/http"
    "os"
    "strconv"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "github.com/redis/go-redis/v9"
    "go.mongodb.org/mongo-driver/v2/bson"
    "go.mongodb.org/mongo-driver/v2/mongo"
    "go.mongodb.org/mongo-driver/v2/mongo/options"
    "go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// Poll option structure
type Option struct {
    ID    int    `json:"id" bson:"id"`
    Name  string `json:"name" bson:"name"`
    Votes int    `json:"votes" bson:"votes"`
}

// Poll structure
type Poll struct {
    ID       bson.ObjectID `json:"id" bson:"_id"`
    OwnerID  bson.ObjectID `json:"-" bson:"ownerId"`
    Question string        `json:"question" bson:"question"`
    Options  []Option      `json:"options" bson:"options"`
    VoterIDs []string      `json:"-" bson:"voterIds,omitempty"`
}

type CreatePollRequest struct {
    Question string   `json:"question"`
    Options  []string `json:"options"`
}

type VoteRequest struct {
    OptionID int `json:"optionId"`
}

type PollResponse struct {
    Poll
    HasVoted bool `json:"hasVoted"`
}

// Check whether browser has already voted
func hasVoted(poll Poll, voterID string) bool {

    for _, id := range poll.VoterIDs {
        if id == voterID {
            return true
        }
    }

    return false
}

// Redis cache key
func voteKey(id bson.ObjectID) string {
    return "poll:" + id.Hex() + ":votes"
}

// Redis Pub/Sub channel
func voteChannel(id bson.ObjectID) string {
    return "poll:" + id.Hex() + ":updates"
}

// Atomic Redis cache update
var saveVotesScript = redis.NewScript(`
    local current = redis.call("HGET", KEYS[1], "_total")
    local incoming = tonumber(ARGV[1])

    if current and tonumber(current) > incoming then
        return 0
    end

    redis.call("HSET", KEYS[1], "_total", ARGV[1])

    for i = 2, #ARGV, 2 do
        redis.call("HSET", KEYS[1], ARGV[i], ARGV[i+1])
    end

    redis.call("EXPIRE", KEYS[1], 300)

    return 1
`)

func saveVotesToRedis(
    ctx context.Context,
    client *redis.Client,
    poll Poll,
) error {

    total := 0

    for _, option := range poll.Options {
        total += option.Votes
    }

    args := []interface{}{total}

    for _, option := range poll.Options {
        args = append(
            args,
            strconv.Itoa(option.ID),
            option.Votes,
        )
    }

    return saveVotesScript.Run(
        ctx,
        client,
        []string{voteKey(poll.ID)},
        args...,
    ).Err()
}

func main() {

    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file loaded")
    }

    jwtSecret := []byte(os.Getenv("JWT_SECRET"))

    if len(jwtSecret) < 32 {
        log.Fatal("JWT_SECRET must be at least 32 bytes")
    }

    // MongoDB connection
    uri := os.Getenv("MONGODB_URI")

    if uri == "" {
        log.Fatal("MONGODB_URI is missing")
    }

    client, err := mongo.Connect(
        options.Client().ApplyURI(uri),
    )

    if err != nil {
        log.Fatal("MongoDB client creation failed")
    }

    defer client.Disconnect(context.Background())

    ctx, cancel := context.WithTimeout(
        context.Background(),
        15*time.Second,
    )

    err = client.Ping(ctx, readpref.Primary())
    cancel()

    if err != nil {
        log.Fatal("MongoDB connection failed:", err)
    }

    log.Println("MongoDB connected successfully!")

    dbName := os.Getenv("DB_NAME")

    if dbName == "" {
        dbName = "livepoll"
    }

    database := client.Database(dbName)

    pollCollection := database.Collection("polls")
    userCollection := database.Collection("users")

    log.Println("Database selected:", database.Name())

    // Create unique email index
    indexCtx, indexCancel := context.WithTimeout(
        context.Background(),
        15*time.Second,
    )

    err = createUserIndex(indexCtx, userCollection)
    indexCancel()

    if err != nil {
        log.Fatal("User index creation failed:", err)
    }

    log.Println("User email index created successfully!")

    // Redis connection
    redisURL := os.Getenv("REDIS_URL")

    if redisURL == "" {
        log.Fatal("REDIS_URL is missing")
    }

    redisOptions, err := redis.ParseURL(redisURL)

    if err != nil {
        log.Fatal("Invalid Redis connection URL")
    }

    redisClient := redis.NewClient(redisOptions)
    defer redisClient.Close()

    redisCtx, redisCancel := context.WithTimeout(
        context.Background(),
        15*time.Second,
    )

    pong, err := redisClient.Ping(redisCtx).Result()
    redisCancel()

    if err != nil {
        log.Fatal("Redis connection failed:", err)
    }

    log.Println("Redis connected successfully!")
    log.Println("Redis response:", pong)

    // Initialize Gin
    router := gin.Default()

    router.SetTrustedProxies(nil)

    // Enable authentication rate limiting
    router.Use(authRateLimit(redisClient))

    log.Println("Authentication rate limiting enabled!")

    // Register authentication APIs
    registerSignup(router, userCollection)

    // JWT middleware
    authMiddleware := requireAuth(jwtSecret)

    // Health check
    router.GET("/", func(c *gin.Context) {

        c.JSON(200, gin.H{
            "message": "Live Polling Backend is running",
            "status":  "success",
        })
    })

    // Get logged-in user's own polls
    router.GET("/api/polls", authMiddleware, func(c *gin.Context) {

        userID := c.MustGet("userID").(bson.ObjectID)

        ctx, cancel := context.WithTimeout(
            c.Request.Context(),
            10*time.Second,
        )
        defer cancel()

        cursor, err := pollCollection.Find(
            ctx,
            bson.M{"ownerId": userID},
            options.Find().SetProjection(
                bson.M{"voterIds": 0},
            ),
        )

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Failed to fetch polls",
            })
            return
        }

        defer cursor.Close(ctx)

        polls := []Poll{}

        if err := cursor.All(ctx, &polls); err != nil {
            c.JSON(500, gin.H{
                "error": "Failed to read polls",
            })
            return
        }

        c.JSON(200, polls)
    })

    // Get public poll
    router.GET("/api/polls/:id", func(c *gin.Context) {

        c.Header("Cache-Control", "no-store")

        pollID, err := bson.ObjectIDFromHex(c.Param("id"))

        if err != nil {
            c.JSON(400, gin.H{
                "error": "Invalid poll ID",
            })
            return
        }

        ctx, cancel := context.WithTimeout(
            c.Request.Context(),
            10*time.Second,
        )
        defer cancel()

        var poll Poll

        err = pollCollection.FindOne(
            ctx,
            bson.M{"_id": pollID},
        ).Decode(&poll)

        if errors.Is(err, mongo.ErrNoDocuments) {
            c.JSON(404, gin.H{
                "error": "Poll not found",
            })
            return
        }

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Failed to fetch poll",
            })
            return
        }

        voterID, valid := readVoterID(c, jwtSecret)

        alreadyVoted := false

        if valid {

            alreadyVoted = hasVoted(poll, voterID)

        } else {

            if err := ensureVoterID(c, jwtSecret); err != nil {

                c.JSON(500, gin.H{
                    "error": "Failed to initialize voter identity",
                })
                return
            }
        }

        c.JSON(200, PollResponse{
            Poll:     poll,
            HasVoted: alreadyVoted,
        })
    })

    // Create poll - protected API
    router.POST("/api/polls", authMiddleware, func(c *gin.Context) {

        userID := c.MustGet("userID").(bson.ObjectID)

        c.Request.Body = http.MaxBytesReader(
            c.Writer,
            c.Request.Body,
            16384,
        )

        var request CreatePollRequest

        if err := c.ShouldBindJSON(&request); err != nil {
            c.JSON(400, gin.H{
                "error": "Invalid request data",
            })
            return
        }

        request.Question = strings.TrimSpace(
            request.Question,
        )

        if request.Question == "" ||
            len(request.Question) > 300 ||
            len(request.Options) < 2 ||
            len(request.Options) > 10 {

            c.JSON(400, gin.H{
                "error": "Enter a question up to 300 bytes and 2 to 10 options",
            })
            return
        }

        pollOptions := []Option{}
        seenOptions := map[string]bool{}

        for i, name := range request.Options {

            name = strings.TrimSpace(name)

            if name == "" || len(name) > 100 {

                c.JSON(400, gin.H{
                    "error": "Each option must contain 1 to 100 bytes",
                })
                return
            }

            normalizedName := strings.ToLower(name)

            if seenOptions[normalizedName] {

                c.JSON(400, gin.H{
                    "error": "Duplicate options are not allowed",
                })
                return
            }

            seenOptions[normalizedName] = true

            pollOptions = append(pollOptions, Option{
                ID:    i + 1,
                Name:  name,
                Votes: 0,
            })
        }

        poll := Poll{
            ID:       bson.NewObjectID(),
            OwnerID:  userID,
            Question: request.Question,
            Options:  pollOptions,
            VoterIDs: []string{},
        }

        ctx, cancel := context.WithTimeout(
            c.Request.Context(),
            10*time.Second,
        )
        defer cancel()

        _, err := pollCollection.InsertOne(ctx, poll)

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Failed to save poll",
            })
            return
        }

        if err := saveVotesToRedis(
            ctx, redisClient, poll,
        ); err != nil {
            log.Println("Redis cache update failed")
        }

        if err := ensureVoterID(c, jwtSecret); err != nil {
            log.Println("Voter identity initialization failed")
        }

        c.JSON(201, PollResponse{
            Poll:     poll,
            HasVoted: false,
        })
    })

    // Delete poll - protected API
    router.DELETE("/api/polls/:id", authMiddleware, func(c *gin.Context) {

        userID := c.MustGet("userID").(bson.ObjectID)

        pollID, err := bson.ObjectIDFromHex(c.Param("id"))

        if err != nil {
            c.JSON(400, gin.H{
                "error": "Invalid poll ID",
            })
            return
        }

        ctx, cancel := context.WithTimeout(
            c.Request.Context(),
            10*time.Second,
        )
        defer cancel()

        filter := bson.M{
            "_id":     pollID,
            "ownerId": userID,
        }

        result, err := pollCollection.DeleteOne(ctx, filter)

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Failed to delete poll",
            })
            return
        }

        if result.DeletedCount == 0 {
            c.JSON(404, gin.H{
                "error": "Poll not found or access denied",
            })
            return
        }

        cleanupCtx, cleanupCancel := context.WithTimeout(
            context.Background(),
            5*time.Second,
        )
        defer cleanupCancel()

        if err := redisClient.Del(
            cleanupCtx,
            voteKey(pollID),
        ).Err(); err != nil {
            log.Println("Redis cache deletion failed")
        }

        if err := redisClient.Publish(
            cleanupCtx,
            voteChannel(pollID),
            "deleted",
        ).Err(); err != nil {
            log.Println("Poll deletion notification failed")
        }

        log.Println("Poll deleted:", pollID.Hex())

        c.JSON(200, gin.H{
            "message": "Poll deleted successfully",
        })
    })

    // Submit vote with duplicate voting protection
    router.POST("/api/polls/:id/vote", func(c *gin.Context) {

        c.Header("Cache-Control", "no-store")

        pollID, err := bson.ObjectIDFromHex(c.Param("id"))

        if err != nil {
            c.JSON(400, gin.H{
                "error": "Invalid poll ID",
            })
            return
        }

        voterID, valid := readVoterID(c, jwtSecret)

        if !valid {
            c.JSON(428, gin.H{
                "error": "Please reopen the poll with cookies enabled before voting",
            })
            return
        }

        c.Request.Body = http.MaxBytesReader(
            c.Writer,
            c.Request.Body,
            1024,
        )

        var request VoteRequest

        if err := c.ShouldBindJSON(&request); err != nil {
            c.JSON(400, gin.H{
                "error": "Invalid vote data",
            })
            return
        }

        if request.OptionID <= 0 {
            c.JSON(400, gin.H{
                "error": "Invalid option ID",
            })
            return
        }

        ctx, cancel := context.WithTimeout(
            c.Request.Context(),
            10*time.Second,
        )
        defer cancel()

        filter := bson.M{
            "_id":        pollID,
            "options.id": request.OptionID,

            "voterIds": bson.M{
                "$ne": voterID,
            },
        }

        update := bson.M{

            "$inc": bson.M{
                "options.$.votes": 1,
            },

            "$addToSet": bson.M{
                "voterIds": voterID,
            },
        }

        opts := options.FindOneAndUpdate().
            SetReturnDocument(options.After).
            SetProjection(bson.M{"voterIds": 0})

        var updatedPoll Poll

        err = pollCollection.FindOneAndUpdate(
            ctx,
            filter,
            update,
            opts,
        ).Decode(&updatedPoll)

        if errors.Is(err, mongo.ErrNoDocuments) {

            var existingPoll Poll

            findErr := pollCollection.FindOne(
                ctx,
                bson.M{"_id": pollID},
            ).Decode(&existingPoll)

            if errors.Is(findErr, mongo.ErrNoDocuments) {
                c.JSON(404, gin.H{
                    "error": "Poll not found",
                })
                return
            }

            if findErr != nil {
                c.JSON(500, gin.H{
                    "error": "Failed to verify vote",
                })
                return
            }

            if hasVoted(existingPoll, voterID) {
                c.JSON(409, gin.H{
                    "error":    "You have already voted in this poll",
                    "hasVoted": true,
                })
                return
            }

            c.JSON(404, gin.H{
                "error": "Option not found",
            })
            return
        }

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Failed to submit vote",
            })
            return
        }

        // Update Redis
        if err := saveVotesToRedis(
            ctx, redisClient, updatedPoll,
        ); err != nil {

            log.Println("Redis cache update failed")

        } else {

            subscribers, err := redisClient.Publish(
                ctx,
                voteChannel(pollID),
                pollID.Hex(),
            ).Result()

            if err != nil {
                log.Println("Redis publish failed")
            } else {
                log.Println(
                    "Vote update published. Subscribers:",
                    subscribers,
                )
            }
        }

        c.JSON(200, PollResponse{
            Poll:     updatedPoll,
            HasVoted: true,
        })
    })

    // Get live poll results
    router.GET("/api/polls/:id/results", func(c *gin.Context) {

        pollID, err := bson.ObjectIDFromHex(c.Param("id"))

        if err != nil {
            c.JSON(400, gin.H{
                "error": "Invalid poll ID",
            })
            return
        }

        ctx, cancel := context.WithTimeout(
            c.Request.Context(),
            10*time.Second,
        )
        defer cancel()

        // Confirm poll still exists
        err = pollCollection.FindOne(
            ctx,
            bson.M{"_id": pollID},
            options.FindOne().SetProjection(
                bson.M{"_id": 1},
            ),
        ).Err()

        if errors.Is(err, mongo.ErrNoDocuments) {
            c.JSON(404, gin.H{
                "error": "Poll not found",
            })
            return
        }

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Failed to verify poll",
            })
            return
        }

        // Get votes from Redis
        cachedVotes, err := redisClient.HGetAll(
            ctx,
            voteKey(pollID),
        ).Result()

        if err == nil && len(cachedVotes) > 1 {

            votes := map[string]int{}
            valid := true

            for field, value := range cachedVotes {

                if field == "_total" {
                    continue
                }

                count, parseErr := strconv.Atoi(value)

                if parseErr != nil {
                    valid = false
                    break
                }

                votes[field] = count
            }

            if valid {
                c.JSON(200, gin.H{
                    "pollId": pollID.Hex(),
                    "votes":  votes,
                    "source": "redis",
                })
                return
            }
        }

        // MongoDB fallback
        var poll Poll

        err = pollCollection.FindOne(
            ctx,
            bson.M{"_id": pollID},
            options.FindOne().SetProjection(
                bson.M{"voterIds": 0},
            ),
        ).Decode(&poll)

        if errors.Is(err, mongo.ErrNoDocuments) {
            c.JSON(404, gin.H{
                "error": "Poll not found",
            })
            return
        }

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Failed to fetch results",
            })
            return
        }

        if err := saveVotesToRedis(
            ctx, redisClient, poll,
        ); err != nil {
            log.Println("Redis cache update failed")
        }

        votes := map[string]int{}

        for _, option := range poll.Options {
            votes[strconv.Itoa(option.ID)] = option.Votes
        }

        c.JSON(200, gin.H{
            "pollId": pollID.Hex(),
            "votes":  votes,
            "source": "mongodb",
        })
    })

    // SSE live updates
    router.GET("/api/polls/:id/stream", func(c *gin.Context) {

        pollID, err := bson.ObjectIDFromHex(c.Param("id"))

        if err != nil {
            c.JSON(400, gin.H{
                "error": "Invalid poll ID",
            })
            return
        }

        ctx := c.Request.Context()

        checkCtx, checkCancel := context.WithTimeout(
            ctx,
            10*time.Second,
        )

        err = pollCollection.FindOne(
            checkCtx,
            bson.M{"_id": pollID},
            options.FindOne().SetProjection(
                bson.M{"_id": 1},
            ),
        ).Err()

        checkCancel()

        if errors.Is(err, mongo.ErrNoDocuments) {
            c.JSON(404, gin.H{
                "error": "Poll not found",
            })
            return
        }

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Failed to verify poll",
            })
            return
        }

        // Subscribe to Redis channel
        pubsub := redisClient.Subscribe(
            ctx,
            voteChannel(pollID),
        )

        defer pubsub.Close()

        subscribeCtx, subscribeCancel :=
            context.WithTimeout(ctx, 10*time.Second)

        _, err = pubsub.Receive(subscribeCtx)

        subscribeCancel()

        if err != nil {
            c.JSON(503, gin.H{
                "error": "Live updates unavailable",
            })
            return
        }

        messages := pubsub.Channel()

        c.Header("Content-Type", "text/event-stream")
        c.Header("Cache-Control", "no-cache")
        c.Header("X-Accel-Buffering", "no")

        c.SSEvent("connected", pollID.Hex())
        c.Writer.Flush()

        log.Println("Live subscriber connected:", pollID.Hex())

        ticker := time.NewTicker(15 * time.Second)

        defer ticker.Stop()

        for {

            select {

            case <-ctx.Done():

                log.Println("Live subscriber disconnected")
                return

            case message, ok := <-messages:

                if !ok {
                    return
                }

                if message.Payload == "deleted" {

                    c.SSEvent("deleted", pollID.Hex())
                    c.Writer.Flush()

                    return
                }

                c.SSEvent("vote", message.Payload)
                c.Writer.Flush()

            case <-ticker.C:

                c.SSEvent("heartbeat", "ping")
                c.Writer.Flush()
            }
        }
    })

    // Start backend
    port := os.Getenv("PORT")

    if port == "" {
        port = "8080"
    }

    if err := router.Run("127.0.0.1:" + port); err != nil {
        log.Fatal("Backend server failed:", err)
    }
}
