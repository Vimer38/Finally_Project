# Task Management Service - Микросервисная архитектура

## Описание проекта

Task Management Service - это микросервисное веб-приложение для управления задачами, построенное на Go. Система состоит из нескольких независимых микросервисов, взаимодействующих через API Gateway.

## Архитектура

### Микросервисы

1. **User Service** (порт 8081)
   - Управление пользователями
   - CRUD операции для пользователей
   - Хранение данных в PostgreSQL

2. **Task Service** (порт 8082)
   - Управление задачами
   - CRUD операции для задач
   - Связь задач с пользователями
   - Хранение данных в PostgreSQL

3. **Notification Service** (порт 8083)
   - Отправка уведомлений
   - Асинхронная обработка через Kafka
   - Поддержка различных типов уведомлений

4. **API Gateway** (порт 8080)
   - Единая точка входа для всех запросов
   - Маршрутизация запросов к микросервисам
   - Кэширование через Redis
   - Circuit Breaker для отказоустойчивости
   - Rate limiting

### Инфраструктура

- **Nginx** (порт 80) - Reverse proxy, единственная точка входа извне
- **PostgreSQL** - Основная база данных
- **Redis** - Кэширование данных
- **Kafka + Zookeeper** - Асинхронная обработка сообщений

## Технологии

- **Go 1.21** - Основной язык разработки
- **Gin** - HTTP веб-фреймворк
- **PostgreSQL** - Реляционная база данных
- **Redis** - Кэш и хранилище ключ-значение
- **Kafka** - Очередь сообщений
- **Docker & Docker Compose** - Контейнеризация
- **Nginx** - Reverse proxy
- **Zap** - Структурированное логирование
- **Circuit Breaker (gobreaker)** - Паттерн отказоустойчивости
- **Rate Limiting** - Ограничение частоты запросов

## Паттерны отказоустойчивости

### 1. Circuit Breaker
Реализован через библиотеку `gobreaker` в API Gateway:
- Автоматическое отключение при превышении порога ошибок
- Автоматическое восстановление после таймаута
- Защита от каскадных сбоев

### 2. Retry механизм
- Автоматические повторные попытки при временных сбоях
- Экспоненциальная задержка между попытками
- Максимум 3 попытки

### 3. Fallback
- При недоступности сервиса используется кэш Redis
- Graceful degradation при сбоях

### 4. Rate Limiting
- Ограничение 100 запросов в секунду на API Gateway
- Защита от перегрузки системы

## API Endpoints

### User Service

- `POST /api/users` - Создать пользователя
- `GET /api/users/:id` - Получить пользователя по ID
- `GET /api/users` - Список всех пользователей

### Task Service

- `POST /api/tasks` - Создать задачу
- `GET /api/tasks/:id` - Получить задачу по ID
- `GET /api/tasks?user_id=xxx` - Список задач (с фильтром по user_id)
- `PUT /api/tasks/:id` - Обновить задачу
- `DELETE /api/tasks/:id` - Удалить задачу

### Notification Service

- `POST /api/notifications` - Отправить уведомление
- `GET /api/notifications?user_id=xxx` - Получить уведомления

### Health Check

- `GET /health` - Проверка здоровья сервиса

## Установка и запуск

### Требования

- Docker и Docker Compose
- Go 1.21+ (для локальной разработки)

### Запуск через Docker Compose

```bash
# Клонировать репозиторий
git clone <repository-url>
cd finaTask

# Запустить все сервисы
docker-compose up -d

# Проверить статус
docker-compose ps

# Просмотр логов
docker-compose logs -f
```

### Локальная разработка

```bash
# Установить зависимости
go mod download

# Запустить PostgreSQL и Redis через Docker
docker-compose up -d postgres redis

# Запустить сервисы по отдельности
cd services/user-service && go run main.go
cd services/task-service && go run main.go
cd services/notification-service && go run main.go
cd services/api-gateway && go run main.go
```

## Тестирование

### Запуск тестов

```bash
# Тесты для всех сервисов
cd services/user-service && go test -v -coverprofile=coverage.out ./...
cd services/task-service && go test -v -coverprofile=coverage.out ./...
cd services/notification-service && go test -v -coverprofile=coverage.out ./...
cd services/api-gateway && go test -v -coverprofile=coverage.out ./...

# Проверка покрытия
go tool cover -func=coverage.out
go tool cover -html=coverage.out
```

### Требования к покрытию

- Минимальное покрытие тестами: **30%** для каждого микросервиса (кроме API Gateway)
- CI/CD пайплайн проверяет покрытие и завершается с ошибкой, если порог не достигнут

## CI/CD

GitLab CI/CD пайплайн включает следующие стадии:

1. **Build** - Сборка всех сервисов
2. **Test** - Запуск тестов для каждого сервиса
3. **Coverage** - Проверка покрытия тестами (минимум 30%)
4. **Deploy** - Развертывание через docker-compose (ручной запуск)

Пайплайн настроен в файле `.gitlab-ci.yml`.

## Структура проекта

```
finaTask/
├── services/
│   ├── user-service/
│   │   ├── main.go
│   │   ├── user_service_test.go
│   │   └── Dockerfile
│   ├── task-service/
│   │   ├── main.go
│   │   ├── task_service_test.go
│   │   └── Dockerfile
│   ├── notification-service/
│   │   ├── main.go
│   │   ├── notification_service_test.go
│   │   └── Dockerfile
│   └── api-gateway/
│       ├── main.go
│       ├── api_gateway_test.go
│       └── Dockerfile
├── nginx/
│   └── nginx.conf
├── docker-compose.yml
├── .gitlab-ci.yml
├── go.mod
└── README.md
```

## Примеры использования

### Создание пользователя

```bash
curl -X POST http://localhost/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "id": "user-123",
    "username": "john_doe",
    "email": "john@example.com"
  }'
```

### Создание задачи

```bash
curl -X POST http://localhost/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "id": "task-123",
    "user_id": "user-123",
    "title": "Complete project",
    "description": "Finish the microservices project",
    "status": "pending"
  }'
```

### Получение задач пользователя

```bash
curl http://localhost/api/tasks?user_id=user-123
```

## Мониторинг и логирование

Все сервисы используют структурированное логирование через `zap`:
- Логирование всех HTTP запросов с метриками (метод, путь, статус, latency)
- Логирование ошибок с контекстом
- Логирование важных событий (создание, обновление, удаление)

## Оптимизация и кэширование

- **Redis кэширование**: GET запросы кэшируются на 5 минут
- **Connection pooling**: Переиспользование соединений с БД
- **Health checks**: Все сервисы имеют health check endpoints

## Безопасность

- Все сервисы доступны только внутри Docker сети
- Единственная точка входа - Nginx на порту 80
- Rate limiting для защиты от DDoS
- Валидация входных данных

## Обоснование архитектурных решений

1. **Микросервисная архитектура**: Позволяет независимо масштабировать и развертывать компоненты
2. **API Gateway**: Централизованная точка входа, единая логика маршрутизации и кэширования
3. **PostgreSQL**: Надежное ACID-совместимое хранилище для критичных данных
4. **Redis**: Быстрое кэширование для снижения нагрузки на БД
5. **Kafka**: Асинхронная обработка уведомлений, повышение отказоустойчивости
6. **Circuit Breaker**: Защита от каскадных сбоев при недоступности сервисов
7. **Docker Compose**: Упрощение развертывания и управления зависимостями

## Дальнейшее развитие

- Добавление аутентификации и авторизации (JWT)
- Метрики и мониторинг (Prometheus, Grafana)
- Распределенная трассировка (Jaeger)
- Улучшение тестового покрытия
- Добавление интеграционных тестов с testcontainers

## Авторы

Команда разработки Yandex.GO

## Лицензия

MIT

