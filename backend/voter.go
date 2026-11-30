
package main

import (
    "crypto/hmac"
    "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
    "encoding/hex"
    "net/http"
    "os"
    "strings"

    "github.com/gin-gonic/gin"
)

const voterCookieName = "livepoll_voter"

// Generate a secure random voter ID
func generateVoterID() (string, error) {

    randomBytes := make([]byte, 32)

    _, err := rand.Read(randomBytes)

    if err != nil {
        return "", err
    }

    return base64.RawURLEncoding.EncodeToString(
        randomBytes,
    ), nil
}

// Sign voter identity using HMAC-SHA256
func signVoterID(id string, secret []byte) []byte {

    mac := hmac.New(sha256.New, secret)

    mac.Write(
        []byte("livepoll-voter-v1:" + id),
    )

    return mac.Sum(nil)
}

// Read and verify existing voter cookie
func readVoterID(
    c *gin.Context,
    secret []byte,
) (string, bool) {

    cookie, err := c.Request.Cookie(voterCookieName)

    if err != nil {
        return "", false
    }

    id, signature, found := strings.Cut(
        cookie.Value,
        ".",
    )

    if !found {
        return "", false
    }

    randomBytes, err :=
        base64.RawURLEncoding.DecodeString(id)

    if err != nil || len(randomBytes) != 32 {
        return "", false
    }

    receivedSignature, err :=
        base64.RawURLEncoding.DecodeString(signature)

    if err != nil {
        return "", false
    }

    expectedSignature := signVoterID(id, secret)

    // Reject modified cookies
    if !hmac.Equal(
        receivedSignature,
        expectedSignature,
    ) {
        return "", false
    }

    // Hash identity before storing it in MongoDB
    hashedID := sha256.Sum256(randomBytes)

    return hex.EncodeToString(hashedID[:]), true
}

// Create voter cookie if one does not exist
func ensureVoterID(
    c *gin.Context,
    secret []byte,
) error {

    // Keep an existing valid identity
    if _, valid := readVoterID(c, secret); valid {
        return nil
    }

    id, err := generateVoterID()

    if err != nil {
        return err
    }

    signature := base64.RawURLEncoding.EncodeToString(
        signVoterID(id, secret),
    )

    cookieValue := id + "." + signature

    // Enable secure cookies for HTTPS deployment
    secure := c.Request.TLS != nil ||
        os.Getenv("COOKIE_SECURE") == "true"

    http.SetCookie(
        c.Writer,
        &http.Cookie{
            Name:     voterCookieName,
            Value:    cookieValue,
            Path:     "/",
            MaxAge:   365 * 24 * 60 * 60,
            HttpOnly: true,
            Secure:   secure,
            SameSite: http.SameSiteLaxMode,
        },
    )

    return nil
}
