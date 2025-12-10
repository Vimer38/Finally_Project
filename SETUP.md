# Инструкция по установке и запуску

## Предварительные требования

- Docker и Docker Compose установлены
- Go 1.21+ (для локальной разработки, опционально)

## Быстрый старт

### 1. Клонирование и подготовка

```bash
# Перейти в директорию проекта
cd finaTask

# Инициализировать Go модули (если нужно)
go mod tidy
```

### 2. Запуск через Docker Compose

```bash
# Запустить все сервисы
docker-compose up -d

# Проверить статус всех контейнеров
docker-compose ps

# Просмотр логов
docker-compose logs -f

# Просмотр логов конкретного сервиса
docker-compose logs -f user-service
docker-compose logs -f task-service
docker-compose logs -f api-gateway
```

### 3. Проверка работоспособности

```bash
# Health check через Nginx
curl http://localhost/health

# Health check API Gateway напрямую
curl http://localhost:8080/health

# Health check User Service
curl http://localhost:8081/health

# Health check Task Service
curl http://localhost:8082/health

# Health check Notification Service
curl http://localhost:8083/health
```

## Локальная разработка

### 1. Запуск инфраструктуры

```bash
# Запустить только инфраструктуру (БД, Redis, Kafka)
docker-compose up -d postgres redis zookeeper kafka
```

### 2. Настройка переменных окружения

Создайте файлы `.env` для каждого сервиса или экспортируйте переменные:

```bash
# User Service
export PORT=8081
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=taskdb

# Task Service
export PORT=8082
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=taskdb

# Notification Service
export PORT=8083
export KAFKA_BROKER=localhost:9092
export KAFKA_TOPIC=notifications

# API Gateway
export PORT=8080
export USER_SERVICE_URL=http://localhost:8081
export TASK_SERVICE_URL=http://localhost:8082
export NOTIFICATION_SERVICE_URL=http://localhost:8083
export REDIS_HOST=localhost
export REDIS_PORT=6379
```

### 3. Запуск сервисов локально

```bash
# Установить зависимости
go mod download

# User Service
cd services/user-service
go run main.go

# Task Service (в новом терминале)
cd services/task-service
go run main.go

# Notification Service (в новом терминале)
cd services/notification-service
go run main.go

# API Gateway (в новом терминале)
cd services/api-gateway
go run main.go
```

## Тестирование

### Запуск всех тестов

```bash
# Из корня проекта
go test ./services/... -v
```

### Тесты с покрытием

```bash
# User Service
cd services/user-service
go test -v -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go tool cover -html=coverage.out

# Task Service
cd services/task-service
go test -v -coverprofile=coverage.out ./...
go tool cover -func=coverage.out

# Notification Service
cd services/notification-service
go test -v -coverprofile=coverage.out ./...
go tool cover -func=coverage.out

# API Gateway
cd services/api-gateway
go test -v -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

### Проверка покрытия

Минимальное покрытие должно быть >= 30% для каждого микросервиса (кроме API Gateway).

## Остановка сервисов

```bash
# Остановить все контейнеры
docker-compose down

# Остановить и удалить volumes (БД будет очищена)
docker-compose down -v
```

## Пересборка образов

```bash
# Пересобрать все образы
docker-compose build

# Пересобрать конкретный сервис
docker-compose build user-service

# Пересобрать и перезапустить
docker-compose up -d --build
```

## Проверка работы Kafka

```bash
# Создать топик (если нужно)
docker exec -it kafka kafka-topics --create --topic notifications --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1

# Просмотр сообщений в топике
docker exec -it kafka kafka-console-consumer --bootstrap-server localhost:9092 --topic notifications --from-beginning
```

## Проверка работы Redis

```bash
# Подключиться к Redis CLI
docker exec -it redis redis-cli

# В Redis CLI:
# KEYS *          # Показать все ключи
# GET api:users   # Получить значение по ключу
# FLUSHALL        # Очистить весь кэш
```

## Проверка работы PostgreSQL

```bash
# Подключиться к PostgreSQL
docker exec -it postgres psql -U postgres -d taskdb

# В PostgreSQL:
# \dt              # Показать все таблицы
# SELECT * FROM users;
# SELECT * FROM tasks;
```

## Устранение проблем

### Сервис не запускается

1. Проверьте логи: `docker-compose logs <service-name>`
2. Убедитесь, что все зависимости запущены
3. Проверьте health checks: `docker-compose ps`

### Ошибки подключения к БД

1. Убедитесь, что PostgreSQL запущен: `docker-compose ps postgres`
2. Проверьте переменные окружения
3. Проверьте сеть Docker: `docker network ls`

### Ошибки Kafka

1. Убедитесь, что Zookeeper запущен перед Kafka
2. Проверьте логи: `docker-compose logs kafka`
3. Подождите несколько секунд после запуска

### Проблемы с портами

Если порты заняты, измените их в `docker-compose.yml`:

```yaml
ports:
  - "8080:80"  # Вместо "80:80"
```

## CI/CD

### Локальный запуск GitLab CI

Для тестирования CI/CD пайплайна локально можно использовать:

```bash
# Установить gitlab-runner (если нужно)
# Запустить пайплайн
gitlab-runner exec docker build
gitlab-runner exec docker test:user-service
```

### Настройка GitLab CI/CD

1. Создайте проект в GitLab
2. Добавьте `.gitlab-ci.yml` в репозиторий
3. Настройте GitLab Runner
4. Пайплайн запустится автоматически при push

## Производительность

### Оптимизация

- Увеличьте лимиты памяти для контейнеров в `docker-compose.yml`
- Настройте connection pooling для PostgreSQL
- Увеличьте размер кэша Redis
- Настройте количество воркеров Nginx

### Мониторинг

```bash
# Использование ресурсов
docker stats

# Логи в реальном времени
docker-compose logs -f --tail=100
```

