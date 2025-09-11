package middleware

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// JWTAuthMiddleware is a middleware function to validate JWT tokens.
func JWTAuthMiddleware(jwtSecret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				log.Printf("Authentication failed: Missing Authorization header for %s %s", c.Request().Method, c.Request().URL.Path)
				return echo.NewHTTPError(http.StatusUnauthorized, "Missing Authorization header")
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				log.Printf("Authentication failed: Invalid Authorization header format for %s %s", c.Request().Method, c.Request().URL.Path)
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid Authorization header format")
			}
			tokenString := parts[1]

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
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

			log.Printf("Authentication successful for %s %s", c.Request().Method, c.Request().URL.Path)
			return next(c)
		}
	}
}
