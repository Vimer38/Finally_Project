package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

type APIGateway struct {
	userServiceURL        string
	taskServiceURL        string
	notificationServiceURL string
	redisClient           *redis.Client
	circuitBreaker        *gobreaker.CircuitBreaker
	logger                *zap.Logger
	rateLimiter           *rate.Limiter
}

func NewAPIGateway(
	userServiceURL, taskServiceURL, notificationServiceURL string,
	redisClient *redis.Client,
	logger *zap.Logger,
) *APIGateway {
	cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:        "ServiceCircuitBreaker",
		MaxRequests: 3,
		Interval:    60 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures > 5
		},
	})

	rl := rate.NewLimiter(rate.Every(time.Second), 100) // 100 запросов в секунду

	return &APIGateway{
		userServiceURL:        userServiceURL,
		taskServiceURL:        taskServiceURL,
		notificationServiceURL: notificationServiceURL,
		redisClient:           redisClient,
		circuitBreaker:        cb,
		logger:                logger,
		rateLimiter:           rl,
	}
}

func (gw *APIGateway) proxyRequest(c *gin.Context, serviceURL string, path string) {
	// Rate limiting
	if !gw.rateLimiter.Allow() {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
		return
	}

	// Circuit breaker
	result, err := gw.circuitBreaker.Execute(func() (interface{}, error) {
		return gw.makeRequest(c, serviceURL, path)
	})

	if err != nil {
		gw.logger.Error("Request failed", zap.Error(err))
		
		// Fallback: попытка получить из кэша
		if cached, cacheErr := gw.getFromCache(c, path); cacheErr == nil {
			c.Data(http.StatusOK, "application/json", cached)
			return
		}

		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Service unavailable", "fallback": "cache miss"})
		return
	}

	response := result.(*http.Response)
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read response"})
		return
	}

	// Кэширование GET запросов
	if c.Request.Method == "GET" {
		gw.cacheResponse(path, body, 5*time.Minute)
	}

	c.Data(response.StatusCode, response.Header.Get("Content-Type"), body)
}

func (gw *APIGateway) makeRequest(c *gin.Context, serviceURL string, path string) (*http.Response, error) {
	url := fmt.Sprintf("%s%s", serviceURL, path)
	if c.Request.URL.RawQuery != "" {
		url += "?" + c.Request.URL.RawQuery
	}

	var body io.Reader
	if c.Request.Body != nil {
		bodyBytes, _ := io.ReadAll(c.Request.Body)
		body = bytes.NewBuffer(bodyBytes)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}

	req, err := http.NewRequest(c.Request.Method, url, body)
	if err != nil {
		return nil, err
	}

	// Копирование заголовков
	for key, values := range c.Request.Header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Retry механизм
	var resp *http.Response
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		resp, err = client.Do(req)
		if err == nil && resp.StatusCode < 500 {
			break
		}
		if i < maxRetries-1 {
			time.Sleep(time.Duration(i+1) * time.Second)
		}
	}

	return resp, err
}

func (gw *APIGateway) cacheResponse(key string, value []byte, ttl time.Duration) {
	ctx := context.Background()
	err := gw.redisClient.Set(ctx, key, value, ttl).Err()
	if err != nil {
		gw.logger.Warn("Failed to cache response", zap.Error(err))
	}
}

func (gw *APIGateway) getFromCache(c *gin.Context, key string) ([]byte, error) {
	ctx := context.Background()
	val, err := gw.redisClient.Get(ctx, key).Bytes()
	return val, err
}

func (gw *APIGateway) setupRoutes() *gin.Engine {
	r := gin.Default()
	r.Use(loggingMiddleware(gw.logger))
	r.Use(rateLimitMiddleware(gw.rateLimiter))

	// User service routes
	r.POST("/api/users", func(c *gin.Context) {
		gw.proxyRequest(c, gw.userServiceURL, "/users")
	})
	r.GET("/api/users/:id", func(c *gin.Context) {
		gw.proxyRequest(c, gw.userServiceURL, c.Request.URL.Path[4:]) // Remove /api
	})
	r.GET("/api/users", func(c *gin.Context) {
		gw.proxyRequest(c, gw.userServiceURL, "/users")
	})

	// Task service routes
	r.POST("/api/tasks", func(c *gin.Context) {
		gw.proxyRequest(c, gw.taskServiceURL, "/tasks")
	})
	r.GET("/api/tasks/:id", func(c *gin.Context) {
		gw.proxyRequest(c, gw.taskServiceURL, c.Request.URL.Path[4:])
	})
	r.GET("/api/tasks", func(c *gin.Context) {
		gw.proxyRequest(c, gw.taskServiceURL, "/tasks")
	})
	r.PUT("/api/tasks/:id", func(c *gin.Context) {
		gw.proxyRequest(c, gw.taskServiceURL, c.Request.URL.Path[4:])
	})
	r.DELETE("/api/tasks/:id", func(c *gin.Context) {
		gw.proxyRequest(c, gw.taskServiceURL, c.Request.URL.Path[4:])
	})

	// Notification service routes
	r.POST("/api/notifications", func(c *gin.Context) {
		gw.proxyRequest(c, gw.notificationServiceURL, "/notifications")
	})
	r.GET("/api/notifications", func(c *gin.Context) {
		gw.proxyRequest(c, gw.notificationServiceURL, "/notifications")
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	return r
}

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal("Failed to initialize logger", err)
	}
	defer logger.Sync()

	redisHost := getEnv("REDIS_HOST", "redis")
	redisPort := getEnv("REDIS_PORT", "6379")

	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", redisHost, redisPort),
		Password: "",
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		logger.Warn("Failed to connect to Redis", zap.Error(err))
	}

	userServiceURL := getEnv("USER_SERVICE_URL", "http://user-service:8081")
	taskServiceURL := getEnv("TASK_SERVICE_URL", "http://task-service:8082")
	notificationServiceURL := getEnv("NOTIFICATION_SERVICE_URL", "http://notification-service:8083")

	gateway := NewAPIGateway(userServiceURL, taskServiceURL, notificationServiceURL, redisClient, logger)

	r := gateway.setupRoutes()

	port := getEnv("PORT", "8080")
	logger.Info("API Gateway starting", zap.String("port", port))
	if err := r.Run(":" + port); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func loggingMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		latency := time.Since(start)
		logger.Info("Gateway Request",
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", latency),
		)
	}
}

func rateLimitMiddleware(limiter *rate.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
			c.Abort()
			return
		}
		c.Next()
	}
}

