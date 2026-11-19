// Package main demonstrates GoCrypt integration with Go-Gin framework.
// This example shows a CRUD application with encrypted configuration.
//
// Made with ❤️ from Claude AI for Golang developers who need Jasypt.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/farizfadian/gocrypt"
)

// ════════════════════════════════════════════════════════════════════════════
// Configuration
// ════════════════════════════════════════════════════════════════════════════

// Config holds application configuration
type Config struct {
	DatabaseHost     string
	DatabasePort     int
	DatabaseUser     string
	DatabasePassword string
	DatabaseName     string
	APIKey           string
	JWTSecret        string
	ServerPort       string
}

// LoadConfig loads and decrypts configuration from environment variables
func LoadConfig() (*Config, error) {
	password := os.Getenv("GOCRYPT_PASSWORD")
	if password == "" {
		return nil, fmt.Errorf("GOCRYPT_PASSWORD environment variable is required")
	}

	// Choose encryptor based on your needs:
	// - NewEncryptor: AES-256-GCM (recommended for new projects)
	// - NewJasyptEncryptor: PBEWithMD5AndDES (compatible with Java Jasypt)
	// - NewJasyptStrongEncryptor: PBKDF2-HMAC-SHA256 + AES-256-CBC (family only, not Java Jasypt)
	
	enc, err := gocrypt.NewEncryptor(password)
	if err != nil {
		return nil, fmt.Errorf("failed to create encryptor: %w", err)
	}

	// Helper function to decrypt if encrypted
	decrypt := func(value string) string {
		if gocrypt.IsEncrypted(value) {
			decrypted, err := enc.DecryptPrefixed(value)
			if err != nil {
				log.Printf("Warning: failed to decrypt value: %v", err)
				return value
			}
			return decrypted
		}
		return value
	}

	port, _ := strconv.Atoi(getEnv("DATABASE_PORT", "5432"))

	return &Config{
		DatabaseHost:     getEnv("DATABASE_HOST", "localhost"),
		DatabasePort:     port,
		DatabaseUser:     decrypt(getEnv("DATABASE_USER", "postgres")),
		DatabasePassword: decrypt(getEnv("DATABASE_PASSWORD", "")),
		DatabaseName:     getEnv("DATABASE_NAME", "myapp"),
		APIKey:           decrypt(getEnv("API_KEY", "")),
		JWTSecret:        decrypt(getEnv("JWT_SECRET", "")),
		ServerPort:       getEnv("SERVER_PORT", "8080"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// ════════════════════════════════════════════════════════════════════════════
// Models
// ════════════════════════════════════════════════════════════════════════════

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// In-memory storage (replace with real database in production)
var (
	users   = make(map[int]*User)
	usersMu sync.RWMutex
	nextID  = 1
)

// ════════════════════════════════════════════════════════════════════════════
// Handlers
// ════════════════════════════════════════════════════════════════════════════

// GetUsers returns all users
func GetUsers(c *gin.Context) {
	usersMu.RLock()
	defer usersMu.RUnlock()

	result := make([]*User, 0, len(users))
	for _, u := range users {
		result = append(result, u)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

// GetUser returns a single user by ID
func GetUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	usersMu.RLock()
	user, exists := users[id]
	usersMu.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}

// CreateUser creates a new user
func CreateUser(c *gin.Context) {
	var input struct {
		Name  string `json:"name" binding:"required"`
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	usersMu.Lock()
	user := &User{
		ID:    nextID,
		Name:  input.Name,
		Email: input.Email,
	}
	users[nextID] = user
	nextID++
	usersMu.Unlock()

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    user,
	})
}

// UpdateUser updates an existing user
func UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var input struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	usersMu.Lock()
	defer usersMu.Unlock()

	user, exists := users[id]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	if input.Name != "" {
		user.Name = input.Name
	}
	if input.Email != "" {
		user.Email = input.Email
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}

// DeleteUser deletes a user
func DeleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	usersMu.Lock()
	defer usersMu.Unlock()

	if _, exists := users[id]; !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	delete(users, id)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "user deleted",
	})
}

// ════════════════════════════════════════════════════════════════════════════
// Middleware
// ════════════════════════════════════════════════════════════════════════════

// APIKeyMiddleware validates API key from header
func APIKeyMiddleware(apiKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if key == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "API key required"})
			c.Abort()
			return
		}

		if key != apiKey {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid API key"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// ════════════════════════════════════════════════════════════════════════════
// Main
// ════════════════════════════════════════════════════════════════════════════

func main() {
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║     GoCrypt + Go-Gin Integration Example                      ║")
	fmt.Println("║     Made with ❤️ from Claude AI for Golang Developers         ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")

	// Load configuration
	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Log configuration (password akan tersensor)
	log.Printf("Database: %s@%s:%d/%s",
		config.DatabaseUser,
		config.DatabaseHost,
		config.DatabasePort,
		config.DatabaseName,
	)

	// Setup Gin
	r := gin.Default()

	// Public routes
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// Protected routes
	api := r.Group("/api/v1")
	if config.APIKey != "" {
		api.Use(APIKeyMiddleware(config.APIKey))
	}

	// User CRUD routes
	api.GET("/users", GetUsers)
	api.GET("/users/:id", GetUser)
	api.POST("/users", CreateUser)
	api.PUT("/users/:id", UpdateUser)
	api.DELETE("/users/:id", DeleteUser)

	// Start server
	addr := ":" + config.ServerPort
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
