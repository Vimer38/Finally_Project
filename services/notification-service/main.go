package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type Notification struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Message   string    `json:"message"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

type NotificationService struct {
	kafkaWriter *kafka.Writer
	logger      *zap.Logger
}

func NewNotificationService(kafkaWriter *kafka.Writer, logger *zap.Logger) *NotificationService {
	return &NotificationService{
		kafkaWriter: kafkaWriter,
		logger:      logger,
	}
}

func (s *NotificationService) SendNotification(c *gin.Context) {
	var notification Notification
	if err := c.ShouldBindJSON(&notification); err != nil {
		s.logger.Error("Failed to bind JSON", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	notification.CreatedAt = time.Now()

	// Отправка в Kafka для асинхронной обработки
	message, err := json.Marshal(notification)
	if err != nil {
		s.logger.Error("Failed to marshal notification", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process notification"})
		return
	}

	err = s.kafkaWriter.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte(notification.UserID),
		Value: message,
	})
	if err != nil {
		s.logger.Error("Failed to write to Kafka", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send notification"})
		return
	}

	s.logger.Info("Notification sent", zap.String("notification_id", notification.ID))
	c.JSON(http.StatusAccepted, gin.H{"message": "Notification queued", "id": notification.ID})
}

func (s *NotificationService) GetNotifications(c *gin.Context) {
	userID := c.Query("user_id")
	
	// В реальном приложении здесь была бы выборка из БД
	// Для примера возвращаем пустой список
	notifications := []Notification{}
	
	if userID != "" {
		// Фильтрация по user_id
		c.JSON(http.StatusOK, notifications)
		return
	}

	c.JSON(http.StatusOK, notifications)
}

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal("Failed to initialize logger", err)
	}
	defer logger.Sync()

	kafkaBroker := getEnv("KAFKA_BROKER", "kafka:9092")
	kafkaTopic := getEnv("KAFKA_TOPIC", "notifications")

	kafkaWriter := &kafka.Writer{
		Addr:     kafka.TCP(kafkaBroker),
		Topic:    kafkaTopic,
		Balancer: &kafka.LeastBytes{},
	}
	defer kafkaWriter.Close()

	service := NewNotificationService(kafkaWriter, logger)

	r := gin.Default()
	r.Use(loggingMiddleware(logger))

	r.POST("/notifications", service.SendNotification)
	r.GET("/notifications", service.GetNotifications)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	port := getEnv("PORT", "8083")
	logger.Info("Notification service starting", zap.String("port", port))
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
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		logger.Info("Request",
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", raw),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", latency),
		)
	}
}

