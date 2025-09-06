package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5" // <<-- ဒီ line ကို ထည့်ပေးပါ
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// createAndConfigureProxy is a helper function to create and configure a reverse proxy
// It takes the target URL, a service name for logging, and the path prefix used by the gateway.
func createAndConfigureProxy(targetURL *url.URL, serviceName string, pathPrefix string) *httputil.ReverseProxy {
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// Customize the Director function
	// This function is called before the request is sent to the backend.
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req) // Apply default director logic first

		// Set the correct Host header for the backend.
		// This is crucial for backends that rely on the Host header (e.g., virtual hosts).
		req.Host = targetURL.Host

		// Strip the gateway's path prefix before forwarding to the backend.
		// Example: If gateway receives /api/laravel/users and backend expects /users,
		// this line removes "/api/laravel".
		req.URL.Path = strings.TrimPrefix(req.URL.Path, pathPrefix)
		req.URL.RawPath = strings.TrimPrefix(req.URL.RawPath, pathPrefix) // Also update RawPath for encoded paths

		// Ensure query parameters are preserved
		req.URL.RawQuery = req.URL.RawQuery

		log.Printf("Forwarding request to %s: %s%s%s (original path: %s)",
			serviceName, req.URL.Host, req.URL.Path, req.URL.RawQuery, req.URL.Path)
	}

	// Custom error handler for the proxy
	// This function is called if there's an error connecting to the backend.
	proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) {
		log.Printf("Proxy error for %s (%s %s): %v", serviceName, req.Method, req.URL.Path, err)
		// Return a generic 502 Bad Gateway error to the client
		http.Error(rw, fmt.Sprintf("Unable to connect to %s backend service", serviceName), http.StatusBadGateway)
	}

	// Modify the transport to have timeouts
	// This prevents the gateway from hanging indefinitely if the backend is slow or unresponsive.
	proxy.Transport = &http.Transport{
		ResponseHeaderTimeout: 10 * time.Second, // Wait up to 10 seconds for response headers
		// You can add more transport settings here, e.g., TLSClientConfig, DialContext
	}

	return proxy
}

// JWTAuthMiddleware သည် JWT token ကို စစ်ဆေးပေးမည့် middleware ဖြစ်သည်။
// <<-- ဒီ function တစ်ခုလုံးကို ဒီနေရာမှာ ထည့်ပေးပါ
func JWTAuthMiddleware(jwtSecret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				log.Printf("Authentication failed: Missing Authorization header for %s %s", c.Request().Method, c.Request().URL.Path)
				return echo.NewHTTPError(http.StatusUnauthorized, "Missing Authorization header")
			}

			// "Bearer <token>" format ကို ဖြုတ်ထုတ်ပါ။
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				log.Printf("Authentication failed: Invalid Authorization header format for %s %s", c.Request().Method, c.Request().URL.Path)
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid Authorization header format")
			}
			tokenString := parts[1]

			// JWT token ကို parse လုပ်ပြီး verify လုပ်ပါ။
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				// Signing method က HMAC ဖြစ်ကြောင်း သေချာပါစေ။
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					log.Printf("Authentication failed: Unexpected signing method: %v for %s %s", token.Header["alg"], c.Request().Method, c.Request().URL.Path)
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(jwtSecret), nil
			})

			if err != nil {
				log.Printf("Authentication failed: Invalid token for %s %s - %v", c.Request().Method, c.Request().URL.Path, err)
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid or expired token")
			}

			if !token.Valid {
				log.Printf("Authentication failed: Token not valid for %s %s", c.Request().Method, c.Request().URL.Path)
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid token")
			}

			// Token valid ဖြစ်ရင် နောက်ထပ် handler ကို ဆက်သွားခွင့်ပြုပါ။
			// လိုအပ်ရင် token claims တွေကို context ထဲမှာ ထည့်ထားနိုင်ပါတယ်။
			// c.Set("user", token.Claims)
			log.Printf("Authentication successful for %s %s", c.Request().Method, c.Request().URL.Path)
			return next(c)
		}
	}
}

// <<-- ဒီအထိ

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	e := echo.New()

	// Global Middleware
	e.Use(middleware.CORS())
	e.Use(middleware.Logger())

	// Health check endpoint
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "API Gateway is healthy"})
	})

	// JWT Secret Key ကို Environment Variable ကနေ ဖတ်ယူပါ။
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		e.Logger.Fatal("JWT_SECRET environment variable not set")
	}

	// --- Configure Authentication Service ---
	// Auth Service ကို Proxy လုပ်ပါမယ်။
	// Auth Service ရဲ့ routes တွေ (e.g., /auth/register, /auth/login) က authentication မလိုပါဘူး။
	authServiceURLStr := os.Getenv("AUTH_SERVICE_URL") // .env မှာ ထည့်ပေးရပါမယ်
	if authServiceURLStr == "" {
		e.Logger.Fatal("AUTH_SERVICE_URL environment variable not set")
	}
	authServiceURL, err := url.Parse(authServiceURLStr)
	if err != nil {
		e.Logger.Fatalf("Invalid AUTH_SERVICE_URL: %v", err)
	}
	authServicePrefix := "/auth" // Gateway ကနေ /auth/register, /auth/login လို ခေါ်မယ်
	authServiceProxy := createAndConfigureProxy(authServiceURL, "AuthService", authServicePrefix)
	e.Any(authServicePrefix+"/*", echo.WrapHandler(authServiceProxy))
	log.Printf("Configured proxy for Auth Service at prefix '%s'", authServicePrefix)

	// --- Protected Routes (Authentication လိုအပ်သော Routes) ---
	protectedRoutes := e.Group("")
	protectedRoutes.Use(JWTAuthMiddleware(jwtSecret)) // JWTAuthMiddleware ကို ဒီ group မှာ ထည့်ထားတယ်

	// --- Configure Laravel Service ---
	laravelURLStr := os.Getenv("LARAVEL_URL")
	if laravelURLStr == "" {
		e.Logger.Fatal("LARAVEL_URL environment variable not set")
	}
	laravelURL, err := url.Parse(laravelURLStr)
	if err != nil {
		e.Logger.Fatalf("Invalid LARAVEL_URL: %v", err)
	}
	laravelPrefix := "/api/laravel"
	laravelProxy := createAndConfigureProxy(laravelURL, "Laravel", laravelPrefix)
	protectedRoutes.Any(laravelPrefix+"/*", echo.WrapHandler(laravelProxy))

	// --- Configure FastAPI Service ---
	fastapiURLStr := os.Getenv("FASTAPI_URL")
	if fastapiURLStr == "" {
		e.Logger.Fatal("FASTAPI_URL environment variable not set")
	}
	fastapiURL, err := url.Parse(fastapiURLStr)
	if err != nil {
		e.Logger.Fatalf("Invalid FastAPI_URL: %v", err)
	}
	fastapiPrefix := "/api/fastapi"
	fastapiProxy := createAndConfigureProxy(fastapiURL, "FastAPI", fastapiPrefix)
	protectedRoutes.Any(fastapiPrefix+"/*", echo.WrapHandler(fastapiProxy))

	// Start server
	e.Logger.Fatal(e.Start(":1323"))
}
