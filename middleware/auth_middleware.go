package middleware

import (
    "net/http"
    "os"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v4"
)

func AuthRole(requiredRole string) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing token"})
            c.Abort()
            return
        }

        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        secret := []byte(os.Getenv("JWT_SECRET"))

        token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
            return secret, nil
        })
        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }

        claims, ok := token.Claims.(jwt.MapClaims)
        if !ok {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid claims"})
            c.Abort()
            return
        }

        // cek role
        role, ok := claims["role"].(string)
        if !ok || role != requiredRole {
            c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
            c.Abort()
            return
        }

        // ✅ simpan semua data penting ke context
        if email, ok := claims["email"].(string); ok {
            c.Set("email", email)
        }
        if name, ok := claims["name"].(string); ok {
            c.Set("name", name)
        }
        if id, ok := claims["id"].(string); ok { // ⬅️ tambahkan ini
            c.Set("id", id)
        }
        c.Set("role", role)

        c.Next()
    }
}
