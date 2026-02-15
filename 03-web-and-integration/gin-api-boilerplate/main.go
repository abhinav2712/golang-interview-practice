package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Set release mode for production
	gin.SetMode(gin.ReleaseMode)
	
	r := gin.Default()
	
	// Custom middleware
	r.Use(LoggingMiddleware())
	r.Use(RecoveryMiddleware())
	
	// Routes
	r.GET("/health", healthCheck)
	r.GET("/ready", readinessCheck)
	
	// API v1
	v1 := r.Group("/api/v1")
	{
		users := v1.Group("/users")
		{
			users.GET("", getUsers)
			users.GET("/:id", getUser)
			users.POST("", createUser)
			users.PUT("/:id", updateUser)
			users.DELETE("/:id", deleteUser)
		}
		
		posts := v1.Group("/posts")
		{
			posts.GET("", getPosts)
			posts.POST("", createPost)
		}
	}
	
	// Start server
	r.Run(":8080")
}

// Health Check - Liveness probe
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"time":   time.Now().Unix(),
	})
}

// Readiness Check - Is service ready to accept traffic?
func readinessCheck(c *gin.Context) {
	// Check DB, cache, etc.
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}

// Logging Middleware
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		
		c.Next() // Process request
		
		latency := time.Since(start)
		status := c.Writer.Status()
		
		println(path, status, latency)
	}
}

// Recovery Middleware - Panic recovery
func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "Internal server error",
				})
			}
		}()
		c.Next()
	}
}

// JWT Middleware (stub)
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		// Verify JWT here
		c.Set("userID", "123")
		c.Next()
	}
}

// Handlers

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var users = []User{
	{ID: 1, Name: "Alice", Email: "alice@example.com"},
	{ID: 2, Name: "Bob", Email: "bob@example.com"},
}

func getUsers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func getUser(c *gin.Context) {
	id := c.Param("id")
	// Return user by id
	c.JSON(http.StatusOK, gin.H{"id": id})
}

func createUser(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	users = append(users, user)
	c.JSON(http.StatusCreated, user)
}

func updateUser(c *gin.Context) {
	id := c.Param("id")
	var user User
	c.ShouldBindJSON(&user)
	c.JSON(http.StatusOK, gin.H{"id": id, "user": user})
}

func deleteUser(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"deleted": id})
}

type Post struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

var posts []Post

func getPosts(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"posts": posts})
}

func createPost(c *gin.Context) {
	var post Post
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	posts = append(posts, post)
	c.JSON(http.StatusCreated, post)
}
