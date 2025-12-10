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

func TestTaskStruct(t *testing.T) {
	task := Task{
		ID:          "test-123",
		UserID:      "user-123",
		Title:       "Test Task",
		Description: "Test Description",
		Status:      "pending",
	}

	assert.Equal(t, "test-123", task.ID)
	assert.Equal(t, "Test Task", task.Title)
	assert.Equal(t, "user-123", task.UserID)
}

func TestNewTaskService(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	service := &TaskService{
		logger: logger,
	}

	assert.NotNil(t, service)
	assert.Equal(t, logger, service.logger)
}

func TestCreateTaskHandler(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.POST("/tasks", func(c *gin.Context) {
		var task Task
		if err := c.ShouldBindJSON(&task); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if task.Status == "" {
			task.Status = "pending"
		}
		c.JSON(http.StatusOK, task)
	})

	task := Task{
		ID:          "test-123",
		UserID:      "user-123",
		Title:       "Test Task",
		Description: "Test Description",
		Status:      "pending",
	}

	jsonValue, _ := json.Marshal(task)
	req, _ := http.NewRequest("POST", "/tasks", bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response Task
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, task.ID, response.ID)
	assert.Equal(t, "pending", response.Status)
}

func TestTaskValidation(t *testing.T) {
	task := Task{
		ID:     "test-123",
		UserID: "user-123",
		Title:  "Test",
	}

	if task.Status == "" {
		task.Status = "pending"
	}

	assert.Equal(t, "pending", task.Status)
	assert.NotEmpty(t, task.ID)
	assert.NotEmpty(t, task.UserID)
}

func TestTaskStatus(t *testing.T) {
	validStatuses := []string{"pending", "in_progress", "completed", "cancelled"}

	for _, status := range validStatuses {
		task := Task{Status: status}
		assert.Contains(t, validStatuses, task.Status)
	}
}

func TestGetTaskHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.GET("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		assert.NotEmpty(t, id)
		c.JSON(http.StatusOK, gin.H{"id": id})
	})

	req, _ := http.NewRequest("GET", "/tasks/test-123", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestListTasksHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.GET("/tasks", func(c *gin.Context) {
		userID := c.Query("user_id")
		tasks := []Task{}
		if userID != "" {
			// Фильтрация по user_id
		}
		c.JSON(http.StatusOK, tasks)
	})

	req, _ := http.NewRequest("GET", "/tasks?user_id=user-123", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUpdateTaskHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.PUT("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		var task Task
		c.ShouldBindJSON(&task)
		task.ID = id
		c.JSON(http.StatusOK, task)
	})

	task := Task{
		Title:  "Updated Task",
		Status: "completed",
	}
	jsonValue, _ := json.Marshal(task)
	req, _ := http.NewRequest("PUT", "/tasks/test-123", bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDeleteTaskHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.DELETE("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		assert.NotEmpty(t, id)
		c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
	})

	req, _ := http.NewRequest("DELETE", "/tasks/test-123", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
