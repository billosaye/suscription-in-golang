package main

import (
	"fmt"
	"log"
	"os"

	"github.com/billosaye/subscription-tracker/config"
	"github.com/billosaye/subscription-tracker/routes"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	config.ConnectDB()

	r := routes.SetupRouter()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("🚀 Server running on port", port)
	r.Run(":" + port)
}
