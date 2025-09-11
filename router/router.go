// router/router.go
package router

import (
	"log"
	"net/http"
	"net/url"

	"golang-api-gateway/config"
	"golang-api-gateway/pkg/middleware"
	"golang-api-gateway/pkg/proxy"

	"github.com/labstack/echo/v4"
)

// SetupRoutes configures all the routes for the API Gateway.
func SetupRoutes(e *echo.Echo, cfg *config.Config) {
	// Health check endpoint
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "API Gateway is healthy"})
	})

	// --- Configure Authentication Service ---
	// Auth Service routes do not require authentication.
	authServiceURL, err := url.Parse(cfg.AuthServiceURL)
	if err != nil {
		e.Logger.Fatalf("Invalid AUTH_SERVICE_URL: %v", err)
	}
	authServicePrefix := "/auth"
	authServiceProxy := proxy.CreateAndConfigureProxy(authServiceURL, "AuthService", authServicePrefix)
	e.Any(authServicePrefix+"/*", echo.WrapHandler(authServiceProxy))
	log.Printf("Configured proxy for Auth Service at prefix '%s'", authServicePrefix)

	// --- Protected Routes (Authentication Required) ---
	// All routes within this group will be protected by JWTAuthMiddleware.
	protectedRoutes := e.Group("")
	protectedRoutes.Use(middleware.JWTAuthMiddleware(cfg.JWTSecret))

	// --- Configure Laravel Service ---
	if cfg.LaravelServiceURL != "" {
		laravelURL, err := url.Parse(cfg.LaravelServiceURL)
		if err != nil {
			e.Logger.Fatalf("Invalid LARAVEL_URL: %v", err)
		}
		laravelPrefix := "/api/laravel"
		laravelProxy := proxy.CreateAndConfigureProxy(laravelURL, "Laravel", laravelPrefix)
		protectedRoutes.Any(laravelPrefix+"/*", echo.WrapHandler(laravelProxy))
		log.Printf("Configured proxy for Laravel Service at prefix '%s'", laravelPrefix)
	} else {
		log.Println("Laravel Service URL not configured. Skipping Laravel proxy setup.")
	}

	// --- Configure FastAPI Service ---
	if cfg.FastAPIServiceURL != "" {
		fastapiURL, err := url.Parse(cfg.FastAPIServiceURL)
		if err != nil {
			e.Logger.Fatalf("Invalid FASTAPI_URL: %v", err)
		}
		fastapiPrefix := "/api/fastapi"
		fastapiProxy := proxy.CreateAndConfigureProxy(fastapiURL, "FastAPI", fastapiPrefix)
		protectedRoutes.Any(fastapiPrefix+"/*", echo.WrapHandler(fastapiProxy))
		log.Printf("Configured proxy for FastAPI Service at prefix '%s'", fastapiPrefix)
	} else {
		log.Println("FastAPI Service URL not configured. Skipping FastAPI proxy setup.")
	}

}
