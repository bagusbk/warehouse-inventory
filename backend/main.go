package main

import (
	"log"
	"os"
	"warehouse/config"
	"warehouse/routes"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
)

func main() {
	godotenv.Load()

	config.DBInit()
	config.RunMigration()

	e := echo.New()

	routes.RegisterRoutes(e)

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	log.Printf("Server running on port %s", port)
	e.Logger.Fatal(e.Start("0.0.0.0:" + port))
}
