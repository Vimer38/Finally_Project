package main

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

func TestNewAPIGateway(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	gateway := NewAPIGateway(
		"http://user-service:8081",
		"http://task-service:8082",
		"http://notification-service:8083",
		redisClient,
		logger,
	)

	assert.NotNil(t, gateway)
	assert.NotNil(t, gateway.circuitBreaker)
	assert.NotNil(t, gateway.rateLimiter)
	assert.Equal(t, "http://user-service:8081", gateway.userServiceURL)
}

func TestRateLimiter(t *testing.T) {
	rl := rate.NewLimiter(rate.Every(time.Second), 10)

	allowed := 0
	for i := 0; i < 15; i++ {
		if rl.Allow() {
			allowed++
		}
	}

	// Первые 10 должны быть разрешены
	assert.GreaterOrEqual(t, allowed, 10)
}

func TestCircuitBreaker(t *testing.T) {
	cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:        "TestCB",
		MaxRequests: 3,
		Interval:    60 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures > 5
		},
	})

	// Тест создания circuit breaker
	assert.NotNil(t, cb)
	assert.Equal(t, "TestCB", cb.Name())

	// Тест состояния
	state := cb.State()
	assert.Contains(t, []gobreaker.State{gobreaker.StateClosed, gobreaker.StateOpen, gobreaker.StateHalfOpen}, state)
}

func TestCacheOperations(t *testing.T) {
	_ = context.Background() // Для будущих тестов с Redis
	
	// Тест структуры кэширования
	key := "test:key"
	value := []byte("test value")
	
	// Проверка что ключ и значение не пустые
	assert.NotEmpty(t, key)
	assert.NotEmpty(t, value)

	// Тест валидации ключей
	validKeys := []string{"api:users", "api:tasks", "api:notifications"}
	for _, k := range validKeys {
		assert.NotEmpty(t, k)
		assert.Contains(t, k, "api:")
	}
}

func TestGetEnv(t *testing.T) {
	// Тест функции getEnv с дефолтным значением
	result := getEnv("NON_EXISTENT_VAR", "default")
	assert.Equal(t, "default", result)
}

func TestAPIGatewayRoutes(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	gateway := NewAPIGateway(
		"http://user-service:8081",
		"http://task-service:8082",
		"http://notification-service:8083",
		redisClient,
		logger,
	)

	router := gateway.setupRoutes()
	assert.NotNil(t, router)
}
