package main

import (
    "iGreenFeed-backend/config"
    "iGreenFeed-backend/routes"
)
func main() {
    config.ConnectDB()
    r := routes.SetupRouter()
    r.Run(":3000")
}
