package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/crypto/bcrypt" // Password hashing အတွက်
)

// User struct for storing user information
type User struct {
	ID       string `json:"id"` // For simplicity, using username as ID
	Username string `json:"username"`
	Password string `json:"-"` // Hashed password, don't expose in JSON
}

// Request structs for registration and login
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Response struct for login
type LoginResponse struct {
	Token string `json:"token"`
}

// In-memory user storage (for demonstration purposes)
// In a real application, you would use a database (PostgreSQL, MySQL, MongoDB, etc.)
var users = make(map[string]User) // username -> User object

// JWT Secret Key (loaded from environment)
var jwtSecret string

// --- Helper Functions ---

// hashPassword hashes the given password using bcrypt
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// checkPasswordHash compares a plain password with a hashed password
func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// generateJWT generates a new JWT token for the given user ID
func generateJWT(userID string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(time.Hour * 24).Unix(), // Token expires in 24 hours
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", err
	}
	return signedToken, nil
}

// --- Handlers ---

// registerUser handles new user registration
func registerUser(c echo.Context) error {
	req := new(RegisterRequest)
	if err := c.Bind(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request payload")
	}

	if req.Username == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Username and password are required")
	}

	// Check if user already exists
	if _, exists := users[req.Username]; exists {
		return echo.NewHTTPError(http.StatusConflict, "User with this username already exists")
	}

	// Hash password
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to hash password")
	}

	// Create new user and store (in-memory)
	newUser := User{
		ID:       req.Username, // Using username as ID for simplicity
		Username: req.Username,
		Password: hashedPassword,
	}
	users[req.Username] = newUser

	log.Printf("User registered: %s", newUser.Username)
	return c.JSON(http.StatusCreated, map[string]string{"message": "User registered successfully"})
}

// loginUser handles user login and JWT token generation
func loginUser(c echo.Context) error {
	req := new(LoginRequest)
	if err := c.Bind(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request payload")
	}

	if req.Username == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Username and password are required")
	}

	// Find user
	user, exists := users[req.Username]
	if !exists {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid credentials")
	}

	// Check password
	if !checkPasswordHash(req.Password, user.Password) {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid credentials")
	}

	// Generate JWT token
	token, err := generateJWT(user.ID)
	if err != nil {
		log.Printf("Error generating JWT for user %s: %v", user.Username, err)
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to generate token")
	}

	log.Printf("User logged in: %s", user.Username)
	return c.JSON(http.StatusOK, LoginResponse{Token: token})
}

func main() {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Get JWT Secret Key
	jwtSecret = os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable not set")
	}

	// Get service port
	port := os.Getenv("AUTH_SERVICE_PORT")
	if port == "" {
		port = "8000" // Default port
	}

	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS()) // Allow CORS for API Gateway

	// Routes
	e.POST("/register", registerUser)
	e.POST("/login", loginUser)

	// Start server
	log.Printf("Auth Service starting on port %s", port)
	e.Logger.Fatal(e.Start(":" + port))
}
