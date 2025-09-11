// main.go
package main

import (
	"log"

	"golang-api-gateway/config" // သင့်ရဲ့ module name ပေါ်မူတည်ပြီး ပြင်ဆင်ပါ။
	"golang-api-gateway/router" // သင့်ရဲ့ module name ပေါ်မူတည်ပြီး ပြင်ဆင်ပါ။

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Load configuration from environment variables
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	e := echo.New()

	// Global Middleware
	e.Use(middleware.CORS())
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Setup all routes using the router package
	router.SetupRoutes(e, cfg)

	// Start server
	log.Printf("API Gateway starting on port %s", cfg.Port)
	e.Logger.Fatal(e.Start(":" + cfg.Port))
}
