package utils

import (
    "time"
    "os"
    "github.com/golang-jwt/jwt/v4"
)

func GenerateToken(id, email, role, name string) (string, error) {
    secret := []byte(os.Getenv("JWT_SECRET"))
    claims := jwt.MapClaims{
        "id": id,
        "email": email,
        "role":  role,
        "name":  name,
        "exp":   time.Now().Add(time.Hour * 24).Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(secret)
}
