package config

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
    "github.com/joho/godotenv"
)

var DB *mongo.Database

func ConnectDB() {
    _ = godotenv.Load()
    uri := os.Getenv("MONGO_URI")
    dbName := os.Getenv("DB_NAME")
    fmt.Println("DEBUG:", uri, dbName)

    client, err := mongo.NewClient(options.Client().ApplyURI(uri))
    if err != nil { log.Fatal(err) }

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    err = client.Connect(ctx)
    if err != nil { log.Fatal(err) }

    DB = client.Database(dbName)
    fmt.Println("✅ MongoDB connected:", dbName)
}
