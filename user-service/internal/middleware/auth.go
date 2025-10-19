package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// SimpleAuthMiddleware is a basic auth middleware for development
// TODO: Replace with Asgardeo JWT validation in production
func SimpleAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// Extract token
		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		// For development, we'll just set a mock user_id
		// In production, this would validate the JWT with Asgardeo and extract claims
		c.Set("user_id", "dev-user-123")
		c.Set("email", "dev@example.com")
		c.Set("user_type", "customer")

		c.Next()
	}
}

// TODO: Implement Asgardeo JWT validation
/*
func AsgardeoJWTAuth(cfg config.AsgardeoConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

		// Parse and validate JWT
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Verify signing method
			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}

			// Fetch public key from JWKS endpoint
			publicKey, err := fetchPublicKeyFromJWKS(cfg.JWKSURL, token.Header["kid"].(string))
			if err != nil {
				return nil, err
			}

			return publicKey, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Extract claims
		claims := token.Claims.(jwt.MapClaims)

		// Verify issuer
		if claims["iss"] != cfg.Issuer {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid issuer"})
			c.Abort()
			return
		}

		// Set user context
		c.Set("user_id", claims["sub"])
		c.Set("email", claims["email"])
		c.Set("user_type", claims["user_type"])
		c.Set("scopes", claims["scope"])

		c.Next()
	}
}
*/
