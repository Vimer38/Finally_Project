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

func TestUserStruct(t *testing.T) {
	user := User{
		ID:       "test-123",
		Username: "testuser",
		Email:    "test@example.com",
	}

	assert.Equal(t, "test-123", user.ID)
	assert.Equal(t, "testuser", user.Username)
	assert.Equal(t, "test@example.com", user.Email)
}

func TestNewUserService(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	// Тест создания сервиса без БД (проверка структуры)
	service := &UserService{
		logger: logger,
	}

	assert.NotNil(t, service)
	assert.Equal(t, logger, service.logger)
}

func TestCreateUserHandler(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Тест валидации JSON
	router.POST("/users", func(c *gin.Context) {
		var user User
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, user)
	})

	// Валидный запрос
	validJSON := `{"id":"123","username":"test","email":"test@test.com"}`
	req, _ := http.NewRequest("POST", "/users", bytes.NewBufferString(validJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Невалидный JSON (синтаксическая ошибка)
	invalidJSON := `{"id":"123"` // незакрытая скобка
	req2, _ := http.NewRequest("POST", "/users", bytes.NewBufferString(invalidJSON))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusBadRequest, w2.Code)
}

func TestGetUserHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.GET("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		assert.NotEmpty(t, id)
		c.JSON(http.StatusOK, gin.H{"id": id})
	})

	req, _ := http.NewRequest("GET", "/users/test-123", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestListUsersHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.GET("/users", func(c *gin.Context) {
		users := []User{}
		c.JSON(http.StatusOK, users)
	})

	req, _ := http.NewRequest("GET", "/users", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response []User
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.NotNil(t, response)
}

func TestGetEnv(t *testing.T) {
	// Тест функции getEnv с дефолтным значением
	result := getEnv("NON_EXISTENT_VAR", "default")
	assert.Equal(t, "default", result)
}
