
package main

import (
    "context"
    "errors"
    "log"
    "net/http"
    "net/mail"
    "os"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
    "go.mongodb.org/mongo-driver/v2/bson"
    "go.mongodb.org/mongo-driver/v2/mongo"
    "go.mongodb.org/mongo-driver/v2/mongo/options"
)

// User structure
type User struct {
    ID           bson.ObjectID `json:"id" bson:"_id"`
    Name         string        `json:"name" bson:"name"`
    Email        string        `json:"email" bson:"email"`
    PasswordHash string        `json:"-" bson:"passwordHash"`
    CreatedAt    time.Time     `json:"createdAt" bson:"createdAt"`
}

// Signup request
type SignupRequest struct {
    Name     string `json:"name"`
    Email    string `json:"email"`
    Password string `json:"password"`
}

// Login request
type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

// Create unique email index
func createUserIndex(
    ctx context.Context,
    users *mongo.Collection,
) error {

    _, err := users.Indexes().CreateOne(
        ctx,
        mongo.IndexModel{
            Keys: bson.D{
                {Key: "email", Value: 1},
            },
            Options: options.Index().SetUnique(true),
        },
    )

    return err
}

// Generate JWT token
func generateToken(user User, secret []byte) (string, error) {

    now := time.Now()

    claims := jwt.RegisteredClaims{
        Subject: user.ID.Hex(),
        Issuer: "livepoll",
        IssuedAt: jwt.NewNumericDate(now),
        ExpiresAt: jwt.NewNumericDate(
            now.Add(8 * time.Hour),
        ),
    }

    token := jwt.NewWithClaims(
        jwt.SigningMethodHS256,
        claims,
    )

    return token.SignedString(secret)
}

// Register signup and login APIs
func registerSignup(
    router *gin.Engine,
    users *mongo.Collection,
) {

    secret := []byte(os.Getenv("JWT_SECRET"))

    if len(secret) < 32 {
        log.Fatal("JWT_SECRET must be at least 32 bytes")
    }

    // Signup API
    router.POST("/api/auth/signup", func(c *gin.Context) {

        c.Request.Body = http.MaxBytesReader(
            c.Writer,
            c.Request.Body,
            8192,
        )

        var request SignupRequest

        if err := c.ShouldBindJSON(&request); err != nil {
            c.JSON(400, gin.H{
                "error": "Invalid signup data",
            })
            return
        }

        request.Name = strings.TrimSpace(request.Name)

        request.Email = strings.ToLower(
            strings.TrimSpace(request.Email),
        )

        // Validate name
        if request.Name == "" || len(request.Name) > 100 {
            c.JSON(400, gin.H{
                "error": "Enter a valid name",
            })
            return
        }

        // Validate email
        address, err := mail.ParseAddress(request.Email)

        if err != nil ||
            address.Address != request.Email ||
            len(request.Email) > 254 {

            c.JSON(400, gin.H{
                "error": "Enter a valid email address",
            })
            return
        }

        // Validate password
        if len(request.Password) < 12 ||
            len(request.Password) > 72 {

            c.JSON(400, gin.H{
                "error": "Password must be 12 to 72 bytes",
            })
            return
        }

        // Hash password
        hashedPassword, err := bcrypt.GenerateFromPassword(
            []byte(request.Password),
            bcrypt.DefaultCost,
        )

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Password processing failed",
            })
            return
        }

        user := User{
            ID:           bson.NewObjectID(),
            Name:         request.Name,
            Email:        request.Email,
            PasswordHash: string(hashedPassword),
            CreatedAt:    time.Now().UTC(),
        }

        ctx, cancel := context.WithTimeout(
            c.Request.Context(),
            10*time.Second,
        )
        defer cancel()

        _, err = users.InsertOne(ctx, user)

        if mongo.IsDuplicateKeyError(err) {
            c.JSON(409, gin.H{
                "error": "Email is already registered",
            })
            return
        }

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Failed to create account",
            })
            return
        }

        c.JSON(201, gin.H{
            "message": "Account created successfully",
            "user":    user,
        })
    })

    // Register login API
    registerLogin(router, users, secret)
}

// Login API
func registerLogin(
    router *gin.Engine,
    users *mongo.Collection,
    secret []byte,
) {

    router.POST("/api/auth/login", func(c *gin.Context) {

        c.Request.Body = http.MaxBytesReader(
            c.Writer,
            c.Request.Body,
            8192,
        )

        c.Header("Cache-Control", "no-store")

        var request LoginRequest

        // Read login data
        if err := c.ShouldBindJSON(&request); err != nil {
            c.JSON(400, gin.H{
                "error": "Invalid login data",
            })
            return
        }

        request.Email = strings.ToLower(
            strings.TrimSpace(request.Email),
        )

        // Validate input
        if request.Email == "" ||
            len(request.Email) > 254 ||
            request.Password == "" ||
            len(request.Password) > 72 {

            c.JSON(400, gin.H{
                "error": "Enter valid email and password",
            })
            return
        }

        ctx, cancel := context.WithTimeout(
            c.Request.Context(),
            10*time.Second,
        )
        defer cancel()

        // Find registered user
        var user User

        err := users.FindOne(
            ctx,
            bson.M{"email": request.Email},
        ).Decode(&user)

        if errors.Is(err, mongo.ErrNoDocuments) {
            c.JSON(401, gin.H{
                "error": "Invalid email or password",
            })
            return
        }

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Login failed",
            })
            return
        }

        // Verify password against stored hash
        err = bcrypt.CompareHashAndPassword(
            []byte(user.PasswordHash),
            []byte(request.Password),
        )

        if err != nil {
            c.JSON(401, gin.H{
                "error": "Invalid email or password",
            })
            return
        }

        // Generate JWT token
        token, err := generateToken(user, secret)

        if err != nil {
            c.JSON(500, gin.H{
                "error": "Token generation failed",
            })
            return
        }

        // Successful login
        c.JSON(200, gin.H{
            "message": "Login successful",
            "token":   token,
            "user":    user,
        })
    })
}
