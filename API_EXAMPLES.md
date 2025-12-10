# Примеры использования API в PowerShell

В PowerShell `curl` является алиасом для `Invoke-WebRequest`, который имеет другой синтаксис. Ниже приведены правильные способы выполнения запросов.

## Быстрый способ - использовать скрипт

```powershell
# Запустить готовый скрипт тестирования
.\test-api.ps1
```

## Ручные команды

### 1. Health Check

```powershell
Invoke-RestMethod -Uri "http://localhost/health" -Method Get
```

### 2. Создать пользователя

```powershell
$body = @{
    id = "user-123"
    username = "john_doe"
    email = "john@example.com"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost/api/users" `
    -Method Post `
    -ContentType "application/json" `
    -Body $body
```

### 3. Получить пользователя

```powershell
Invoke-RestMethod -Uri "http://localhost/api/users/user-123" -Method Get
```

### 4. Список всех пользователей

```powershell
Invoke-RestMethod -Uri "http://localhost/api/users" -Method Get
```

### 5. Создать задачу

```powershell
$body = @{
    id = "task-123"
    user_id = "user-123"
    title = "Complete project"
    description = "Finish the microservices project"
    status = "pending"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost/api/tasks" `
    -Method Post `
    -ContentType "application/json" `
    -Body $body
```

### 6. Получить задачу

```powershell
Invoke-RestMethod -Uri "http://localhost/api/tasks/task-123" -Method Get
```

### 7. Список задач (с фильтром по user_id)

```powershell
Invoke-RestMethod -Uri "http://localhost/api/tasks?user_id=user-123" -Method Get
```

### 8. Обновить задачу

```powershell
$body = @{
    title = "Updated title"
    description = "Updated description"
    status = "in_progress"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost/api/tasks/task-123" `
    -Method Put `
    -ContentType "application/json" `
    -Body $body
```

### 9. Удалить задачу

```powershell
Invoke-RestMethod -Uri "http://localhost/api/tasks/task-123" -Method Delete
```

### 10. Отправить уведомление

```powershell
$body = @{
    id = "notif-123"
    user_id = "user-123"
    message = "Your task has been completed"
    type = "info"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost/api/notifications" `
    -Method Post `
    -ContentType "application/json" `
    -Body $body
```

## Альтернатива: использовать curl.exe напрямую

Если у вас установлен curl (не PowerShell алиас), можно использовать:

```powershell
# Использовать curl.exe напрямую (если установлен)
curl.exe -X POST http://localhost/api/users `
  -H "Content-Type: application/json" `
  -d '{\"id\":\"user-123\",\"username\":\"john_doe\",\"email\":\"john@example.com\"}'
```

## Использование Postman или других инструментов

Также можно использовать:
- **Postman** - https://www.postman.com/
- **Insomnia** - https://insomnia.rest/
- **HTTPie** - https://httpie.io/
- **Thunder Client** (расширение VS Code)

## Примеры для других инструментов

### cURL (Linux/Mac/Git Bash)

```bash
# Создать пользователя
curl -X POST http://localhost/api/users \
  -H "Content-Type: application/json" \
  -d '{"id":"user-123","username":"john_doe","email":"john@example.com"}'
```

### HTTPie

```bash
http POST http://localhost/api/users \
  id=user-123 \
  username=john_doe \
  email=john@example.com
```

