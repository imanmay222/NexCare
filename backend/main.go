package main

import (
	"log"
	"nexcare/backend/config"
	"nexcare/backend/routes"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	// "nexcare/backend/middleware"
)

func main() {
	log.Println("Welcome to NexCare")

	// log.Println(os.Getenv("DB_URL"))
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file loaded, using environment variables:", err)
	}
	config.ConnectDB()
	config.ConnectRedis()
	app := gin.Default()

	allowedOrigins := []string{"http://localhost:3000", "https://nexcare.netlify.app"}
	if frontendURL := os.Getenv("FRONTEND_URL"); frontendURL != "" {
		allowedOrigins = append(allowedOrigins, frontendURL)
	}

	app.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	routes.RegisterUserRoutes(app)
	routes.PatientRoutes(app)
	routes.DoctorRoutes(app)
	routes.PaymentRoutes(app)
	routes.WebSocketsRoutes(app)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}
	if err := app.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
