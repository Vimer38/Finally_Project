package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

type Task struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TaskService struct {
	db     *sql.DB
	logger *zap.Logger
}

func NewTaskService(db *sql.DB, logger *zap.Logger) *TaskService {
	return &TaskService{
		db:     db,
		logger: logger,
	}
}

func (s *TaskService) CreateTask(c *gin.Context) {
	var task Task
	if err := c.ShouldBindJSON(&task); err != nil {
		s.logger.Error("Failed to bind JSON", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if task.Status == "" {
		task.Status = "pending"
	}

	now := time.Now()
	query := `INSERT INTO tasks (id, user_id, title, description, status, created_at, updated_at) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, user_id, title, description, status, created_at, updated_at`
	err := s.db.QueryRow(query, task.ID, task.UserID, task.Title, task.Description, task.Status, now, now).Scan(
		&task.ID, &task.UserID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt,
	)
	if err != nil {
		s.logger.Error("Failed to create task", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task"})
		return
	}

	s.logger.Info("Task created", zap.String("task_id", task.ID))
	c.JSON(http.StatusCreated, task)
}

func (s *TaskService) GetTask(c *gin.Context) {
	id := c.Param("id")

	var task Task
	query := `SELECT id, user_id, title, description, status, created_at, updated_at FROM tasks WHERE id = $1`
	err := s.db.QueryRow(query, id).Scan(&task.ID, &task.UserID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			s.logger.Warn("Task not found", zap.String("task_id", id))
			c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
			return
		}
		s.logger.Error("Failed to get task", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get task"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func (s *TaskService) ListTasks(c *gin.Context) {
	userID := c.Query("user_id")
	
	var rows *sql.Rows
	var err error
	
	if userID != "" {
		rows, err = s.db.Query("SELECT id, user_id, title, description, status, created_at, updated_at FROM tasks WHERE user_id = $1 ORDER BY created_at DESC", userID)
	} else {
		rows, err = s.db.Query("SELECT id, user_id, title, description, status, created_at, updated_at FROM tasks ORDER BY created_at DESC")
	}
	
	if err != nil {
		s.logger.Error("Failed to list tasks", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list tasks"})
		return
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.ID, &task.UserID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt); err != nil {
			s.logger.Error("Failed to scan task", zap.Error(err))
			continue
		}
		tasks = append(tasks, task)
	}

	c.JSON(http.StatusOK, tasks)
}

func (s *TaskService) UpdateTask(c *gin.Context) {
	id := c.Param("id")
	
	var task Task
	if err := c.ShouldBindJSON(&task); err != nil {
		s.logger.Error("Failed to bind JSON", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `UPDATE tasks SET title = $1, description = $2, status = $3, updated_at = $4 WHERE id = $5 
	          RETURNING id, user_id, title, description, status, created_at, updated_at`
	err := s.db.QueryRow(query, task.Title, task.Description, task.Status, time.Now(), id).Scan(
		&task.ID, &task.UserID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
			return
		}
		s.logger.Error("Failed to update task", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task"})
		return
	}

	s.logger.Info("Task updated", zap.String("task_id", id))
	c.JSON(http.StatusOK, task)
}

func (s *TaskService) DeleteTask(c *gin.Context) {
	id := c.Param("id")

	result, err := s.db.Exec("DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		s.logger.Error("Failed to delete task", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	s.logger.Info("Task deleted", zap.String("task_id", id))
	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal("Failed to initialize logger", err)
	}
	defer logger.Sync()

	dbHost := getEnv("DB_HOST", "postgres")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "taskdb")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		logger.Fatal("Failed to ping database", zap.Error(err))
	}

	// Create tasks table if not exists
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS tasks (
		id VARCHAR(255) PRIMARY KEY,
		user_id VARCHAR(255) NOT NULL,
		title VARCHAR(255) NOT NULL,
		description TEXT,
		status VARCHAR(50) NOT NULL DEFAULT 'pending',
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL
	)`
	if _, err := db.Exec(createTableQuery); err != nil {
		logger.Fatal("Failed to create tasks table", zap.Error(err))
	}

	logger.Info("Tasks table created or already exists")

	service := NewTaskService(db, logger)

	r := gin.Default()
	r.Use(loggingMiddleware(logger))

	r.POST("/tasks", service.CreateTask)
	r.GET("/tasks/:id", service.GetTask)
	r.GET("/tasks", service.ListTasks)
	r.PUT("/tasks/:id", service.UpdateTask)
	r.DELETE("/tasks/:id", service.DeleteTask)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	port := getEnv("PORT", "8082")
	logger.Info("Task service starting", zap.String("port", port))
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

