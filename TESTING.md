# Инструкция по тестированию

## Быстрый запуск всех тестов

```powershell
# Запустить скрипт для всех тестов
.\run-tests.ps1
```

## Ручной запуск тестов

### User Service

```powershell
cd services/user-service
go test -v -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go tool cover -html=coverage.out  # Откроет HTML отчет в браузере
cd ../..
```

### Task Service

```powershell
cd services/task-service
go test -v -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
cd ../..
```

### Notification Service

```powershell
cd services/notification-service
go test -v -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
cd ../..
```

### API Gateway

```powershell
cd services/api-gateway
go test -v -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
cd ../..
```

## Запуск всех тестов из корня проекта

```powershell
# Все тесты сразу
go test ./services/... -v

# С покрытием
go test ./services/... -v -coverprofile=coverage.out
go tool cover -func=coverage.out
```

## Проверка покрытия

### Минимальные требования

- **User Service**: >= 30%
- **Task Service**: >= 30%
- **Notification Service**: >= 30%
- **API Gateway**: покрытие не требуется (но приветствуется)

### Просмотр покрытия

```powershell
# Текстовый отчет
go tool cover -func=coverage.out

# HTML отчет (откроется в браузере)
go tool cover -html=coverage.out
```

## Интеграционные тесты

Для интеграционных тестов с реальной БД можно использовать:

1. **Testcontainers** (рекомендуется)
2. **Docker Compose** для тестовой среды
3. **Моки** для изоляции тестов

## Пример интеграционного теста

```go
func TestUserServiceIntegration(t *testing.T) {
    // Использовать testcontainers для PostgreSQL
    // Или использовать docker-compose для тестовой БД
}
```

## CI/CD проверка покрытия

GitLab CI/CD автоматически проверяет покрытие при каждом коммите:

```yaml
check-coverage:user-service:
  script:
    - go test -coverprofile=coverage.out ./...
    - COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//')
    - if (( $(echo "$COVERAGE < 30" | bc -l) )); then exit 1; fi
```

## Устранение проблем

### Низкое покрытие

Если покрытие ниже 30%:
1. Добавьте больше тестов для основных функций
2. Протестируйте обработку ошибок
3. Добавьте тесты для edge cases

### Тесты не компилируются

```powershell
# Обновить зависимости
go mod tidy

# Проверить синтаксис
go build ./services/...
```

### Тесты падают

```powershell
# Запустить с подробным выводом
go test -v ./services/user-service

# Запустить конкретный тест
go test -v -run TestUserStruct ./services/user-service
```

## Полезные флаги

- `-v` - подробный вывод
- `-cover` - включить покрытие
- `-coverprofile=file.out` - сохранить покрытие в файл
- `-run TestName` - запустить только конкретный тест
- `-count=1` - отключить кэширование результатов

## Примеры команд

```powershell
# Только тесты без покрытия
go test ./services/user-service

# С покрытием и подробным выводом
go test -v -cover ./services/user-service

# Конкретный тест
go test -v -run TestUserStruct ./services/user-service

# Все тесты с покрытием
go test -v -cover ./services/...

# HTML отчет покрытия
go test -coverprofile=coverage.out ./services/user-service
go tool cover -html=coverage.out
```

