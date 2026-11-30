
package main

import (
    "errors"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "go.mongodb.org/mongo-driver/v2/bson"
)

// JWT authentication middleware
func requireAuth(secret []byte) gin.HandlerFunc {

    return func(c *gin.Context) {

        // Read authorization header
        authorization := c.GetHeader("Authorization")

        if authorization == "" {

            c.AbortWithStatusJSON(401, gin.H{
                "error": "Authentication required",
            })

            return
        }

        // Extract Bearer token
        parts := strings.Fields(authorization)

        if len(parts) != 2 ||
            !strings.EqualFold(parts[0], "Bearer") {

            c.AbortWithStatusJSON(401, gin.H{
                "error": "Invalid authorization format",
            })

            return
        }

        tokenString := parts[1]

        claims := &jwt.RegisteredClaims{}

        // Verify JWT token
        token, err := jwt.ParseWithClaims(
            tokenString,
            claims,

            func(token *jwt.Token) (interface{}, error) {

                if token.Method != jwt.SigningMethodHS256 {

                    return nil, errors.New(
                        "Invalid signing algorithm",
                    )
                }

                return secret, nil
            },

            jwt.WithValidMethods([]string{"HS256"}),
            jwt.WithIssuer("livepoll"),
            jwt.WithExpirationRequired(),
        )

        // Reject invalid or expired tokens
        if err != nil || !token.Valid {

            c.AbortWithStatusJSON(401, gin.H{
                "error": "Invalid or expired token",
            })

            return
        }

        // Extract authenticated user ID
        userID, err := bson.ObjectIDFromHex(
            claims.Subject,
        )

        if err != nil || userID.IsZero() {

            c.AbortWithStatusJSON(401, gin.H{
                "error": "Invalid user identity",
            })

            return
        }

        // Store user identity in Gin context
        c.Set("userID", userID)

        // Continue to the protected API
        c.Next()
    }
}
