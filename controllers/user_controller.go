package controllers

import (
    "context"
    "net/http"
    "time"
    "iGreenFeed-backend/config"
    "iGreenFeed-backend/models"
    "iGreenFeed-backend/utils"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
)

var userCol *mongo.Collection

func GetMyProfile(c *gin.Context) {
    id := c.GetString("id")
    email := c.GetString("email")
    name  := c.GetString("name")
    role  := c.GetString("role")

    c.JSON(http.StatusOK, gin.H{
        "id": id,
        "email": email,
        "name":  name,
        "role":  role,
    })
}

func Register(c *gin.Context) {
    userCol = config.DB.Collection("users")
    var user models.User
    if err := c.ShouldBindJSON(&user); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    hash, _ := bcrypt.GenerateFromPassword([]byte(user.Password), 14)
    user.Password = string(hash)

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    _, err := userCol.InsertOne(ctx, user)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"message": "User registered"})
}

func Login(c *gin.Context) {
    userCol = config.DB.Collection("users")
    var req models.User
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    var user models.User
    err := userCol.FindOne(ctx, bson.M{"email": req.Email}).Decode(&user)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email/password"})
        return
    }

    if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email/password"})
        return
    }

    userID := user.ID.Hex()
    token, _ := utils.GenerateToken(userID, user.Email, user.Role, user.Name)
    c.JSON(http.StatusOK, gin.H{"token": token})
}

func GetUsers(c *gin.Context) {
    userCol = config.DB.Collection("users")
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    cursor, err := userCol.Find(ctx, bson.M{})
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    defer cursor.Close(ctx)

    var users []models.User
    for cursor.Next(ctx) {
        var u models.User
        cursor.Decode(&u)
        u.Password = "" // hide password
        users = append(users, u)
    }

    c.JSON(http.StatusOK, users)
}