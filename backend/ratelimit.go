
package main

import (
    "context"
    "crypto/sha256"
    "encoding/hex"
    "log"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/redis/go-redis/v9"
)

const authRequestLimit = 10
const authWindowSeconds = 60

// Atomic Redis rate limiting script
var rateLimitScript = redis.NewScript(`
    local count = redis.call("INCR", KEYS[1])

    if count == 1 then
        redis.call("EXPIRE", KEYS[1], ARGV[1])
    end

    return count
`)

// Authentication rate limiting middleware
func authRateLimit(
    client *redis.Client,
) gin.HandlerFunc {

    return func(c *gin.Context) {

        path := c.Request.URL.Path

        // Apply only to signup and login APIs
        if c.Request.Method != "POST" ||
            (path != "/api/auth/login" &&
                path != "/api/auth/signup") {

            c.Next()
            return
        }

        // Identify requesting IP address
        ip := c.ClientIP()

        // Hash IP before storing Redis key
        hashedIP := sha256.Sum256([]byte(ip))

        key := "ratelimit:auth:" +
            hex.EncodeToString(hashedIP[:])

        ctx, cancel := context.WithTimeout(
            c.Request.Context(),
            2*time.Second,
        )

        defer cancel()

        // Increment request count
        count, err := rateLimitScript.Run(
            ctx,
            client,
            []string{key},
            authWindowSeconds,
        ).Int64()

        // Reject requests if rate limiter fails
        if err != nil {

            log.Println("Rate limiter unavailable")

            c.AbortWithStatusJSON(503, gin.H{
                "error": "Authentication temporarily unavailable",
            })

            return
        }

        // Block excessive requests
        if count > authRequestLimit {

            c.Header("Retry-After", "60")

            c.AbortWithStatusJSON(429, gin.H{
                "error": "Too many requests. Please try again later.",
            })

            return
        }

        // Allow valid request
        c.Next()
    }
}
