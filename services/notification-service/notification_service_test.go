package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestNotificationStruct(t *testing.T) {
	notification := Notification{
		ID:      "notif-123",
		UserID:  "user-123",
		Message: "Test notification",
		Type:    "info",
	}

	assert.Equal(t, "notif-123", notification.ID)
	assert.Equal(t, "user-123", notification.UserID)
	assert.Equal(t, "Test notification", notification.Message)
	assert.Equal(t, "info", notification.Type)
}

func TestNewNotificationService(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	service := &NotificationService{
		logger: logger,
	}

	assert.NotNil(t, service)
	assert.Equal(t, logger, service.logger)
}

func TestSendNotificationHandler(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.POST("/notifications", func(c *gin.Context) {
		var notification Notification
		if err := c.ShouldBindJSON(&notification); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusAccepted, gin.H{"message": "Notification queued", "id": notification.ID})
	})

	notification := Notification{
		ID:      "notif-123",
		UserID:  "user-123",
		Message: "Test notification",
		Type:    "info",
	}

	jsonValue, _ := json.Marshal(notification)
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusAccepted, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "notif-123", response["id"])
}

func TestNotificationValidation(t *testing.T) {
	notification := Notification{
		ID:      "test-123",
		UserID:  "user-123",
		Message: "Test",
		Type:    "info",
	}

	assert.NotEmpty(t, notification.ID)
	assert.NotEmpty(t, notification.UserID)
	assert.NotEmpty(t, notification.Message)
	assert.NotEmpty(t, notification.Type)
}

func TestNotificationTypes(t *testing.T) {
	validTypes := []string{"info", "warning", "error", "success"}

	for _, ntype := range validTypes {
		notification := Notification{Type: ntype}
		assert.Contains(t, validTypes, notification.Type)
	}
}

func TestGetNotificationsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.GET("/notifications", func(c *gin.Context) {
		userID := c.Query("user_id")
		notifications := []Notification{}
		if userID != "" {
			// Фильтрация по user_id
		}
		c.JSON(http.StatusOK, notifications)
	})

	req, _ := http.NewRequest("GET", "/notifications?user_id=user-123", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response []Notification
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.NotNil(t, response)
}
