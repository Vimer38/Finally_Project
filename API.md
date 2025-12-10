# API Документация

## Базовый URL

```
http://localhost/api
```

Все запросы проходят через Nginx на порту 80, который проксирует их к API Gateway.

## User Service Endpoints

### Создать пользователя

**POST** `/api/users`

**Request Body**:
```json
{
  "id": "user-123",
  "username": "john_doe",
  "email": "john@example.com"
}
```

**Response** (201 Created):
```json
{
  "id": "user-123",
  "username": "john_doe",
  "email": "john@example.com",
  "created_at": "2024-01-01T12:00:00Z"
}
```

**Ошибки**:
- `400 Bad Request` - Невалидный JSON или отсутствуют обязательные поля
- `500 Internal Server Error` - Ошибка сервера

---

### Получить пользователя по ID

**GET** `/api/users/:id`

**Response** (200 OK):
```json
{
  "id": "user-123",
  "username": "john_doe",
  "email": "john@example.com",
  "created_at": "2024-01-01T12:00:00Z"
}
```

**Ошибки**:
- `404 Not Found` - Пользователь не найден
- `500 Internal Server Error` - Ошибка сервера

---

### Список всех пользователей

**GET** `/api/users`

**Response** (200 OK):
```json
[
  {
    "id": "user-123",
    "username": "john_doe",
    "email": "john@example.com",
    "created_at": "2024-01-01T12:00:00Z"
  },
  {
    "id": "user-456",
    "username": "jane_doe",
    "email": "jane@example.com",
    "created_at": "2024-01-02T12:00:00Z"
  }
]
```

---

## Task Service Endpoints

### Создать задачу

**POST** `/api/tasks`

**Request Body**:
```json
{
  "id": "task-123",
  "user_id": "user-123",
  "title": "Complete project",
  "description": "Finish the microservices project",
  "status": "pending"
}
```

**Поля**:
- `id` (required) - Уникальный идентификатор задачи
- `user_id` (required) - ID пользователя-владельца
- `title` (required) - Название задачи
- `description` (optional) - Описание задачи
- `status` (optional) - Статус задачи (по умолчанию "pending")

**Возможные статусы**: `pending`, `in_progress`, `completed`, `cancelled`

**Response** (201 Created):
```json
{
  "id": "task-123",
  "user_id": "user-123",
  "title": "Complete project",
  "description": "Finish the microservices project",
  "status": "pending",
  "created_at": "2024-01-01T12:00:00Z",
  "updated_at": "2024-01-01T12:00:00Z"
}
```

---

### Получить задачу по ID

**GET** `/api/tasks/:id`

**Response** (200 OK):
```json
{
  "id": "task-123",
  "user_id": "user-123",
  "title": "Complete project",
  "description": "Finish the microservices project",
  "status": "pending",
  "created_at": "2024-01-01T12:00:00Z",
  "updated_at": "2024-01-01T12:00:00Z"
}
```

**Ошибки**:
- `404 Not Found` - Задача не найдена

---

### Список задач

**GET** `/api/tasks`

**Query Parameters**:
- `user_id` (optional) - Фильтр по ID пользователя

**Примеры**:
- `/api/tasks` - Все задачи
- `/api/tasks?user_id=user-123` - Задачи конкретного пользователя

**Response** (200 OK):
```json
[
  {
    "id": "task-123",
    "user_id": "user-123",
    "title": "Complete project",
    "description": "Finish the microservices project",
    "status": "pending",
    "created_at": "2024-01-01T12:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z"
  }
]
```

---

### Обновить задачу

**PUT** `/api/tasks/:id`

**Request Body**:
```json
{
  "title": "Updated title",
  "description": "Updated description",
  "status": "in_progress"
}
```

**Response** (200 OK):
```json
{
  "id": "task-123",
  "user_id": "user-123",
  "title": "Updated title",
  "description": "Updated description",
  "status": "in_progress",
  "created_at": "2024-01-01T12:00:00Z",
  "updated_at": "2024-01-01T13:00:00Z"
}
```

**Ошибки**:
- `404 Not Found` - Задача не найдена
- `400 Bad Request` - Невалидный JSON

---

### Удалить задачу

**DELETE** `/api/tasks/:id`

**Response** (200 OK):
```json
{
  "message": "Task deleted successfully"
}
```

**Ошибки**:
- `404 Not Found` - Задача не найдена

---

## Notification Service Endpoints

### Отправить уведомление

**POST** `/api/notifications`

**Request Body**:
```json
{
  "id": "notif-123",
  "user_id": "user-123",
  "message": "Your task has been completed",
  "type": "info"
}
```

**Поля**:
- `id` (required) - Уникальный идентификатор уведомления
- `user_id` (required) - ID пользователя-получателя
- `message` (required) - Текст уведомления
- `type` (required) - Тип уведомления

**Возможные типы**: `info`, `warning`, `error`, `success`

**Response** (202 Accepted):
```json
{
  "message": "Notification queued",
  "id": "notif-123"
}
```

**Примечание**: Уведомления обрабатываются асинхронно через Kafka.

---

### Получить уведомления

**GET** `/api/notifications`

**Query Parameters**:
- `user_id` (optional) - Фильтр по ID пользователя

**Response** (200 OK):
```json
[
  {
    "id": "notif-123",
    "user_id": "user-123",
    "message": "Your task has been completed",
    "type": "info",
    "created_at": "2024-01-01T12:00:00Z"
  }
]
```

---

## Health Check

### Проверка здоровья сервиса

**GET** `/health`

**Response** (200 OK):
```json
{
  "status": "healthy"
}
```

Доступен на всех сервисах и через API Gateway.

---

## Обработка ошибок

### Формат ошибки

```json
{
  "error": "Описание ошибки"
}
```

### HTTP коды статуса

- `200 OK` - Успешный запрос
- `201 Created` - Ресурс создан
- `202 Accepted` - Запрос принят к обработке
- `400 Bad Request` - Невалидный запрос
- `404 Not Found` - Ресурс не найден
- `429 Too Many Requests` - Превышен лимит запросов
- `500 Internal Server Error` - Ошибка сервера
- `503 Service Unavailable` - Сервис недоступен (с fallback на кэш)

---

## Кэширование

- GET запросы кэшируются в Redis на 5 минут
- При недоступности сервиса используется кэш (fallback)
- Кэш автоматически обновляется при изменении данных

---

## Rate Limiting

- Лимит: 100 запросов в секунду на API Gateway
- При превышении лимита возвращается `429 Too Many Requests`

---

## Примеры использования

### Создание пользователя и задачи

```bash
# 1. Создать пользователя
curl -X POST http://localhost/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "id": "user-123",
    "username": "john_doe",
    "email": "john@example.com"
  }'

# 2. Создать задачу для пользователя
curl -X POST http://localhost/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "id": "task-123",
    "user_id": "user-123",
    "title": "Complete project",
    "description": "Finish the microservices project",
    "status": "pending"
  }'

# 3. Получить задачи пользователя
curl http://localhost/api/tasks?user_id=user-123

# 4. Обновить статус задачи
curl -X PUT http://localhost/api/tasks/task-123 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Complete project",
    "description": "Finish the microservices project",
    "status": "in_progress"
  }'

# 5. Отправить уведомление
curl -X POST http://localhost/api/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "id": "notif-123",
    "user_id": "user-123",
    "message": "Your task is in progress",
    "type": "info"
  }'
```

---

## Circuit Breaker

При недоступности сервиса:
1. Circuit Breaker размыкает цепь после 5 последовательных ошибок
2. Запросы не проходят к недоступному сервису
3. Используется fallback на кэш Redis (если доступен)
4. Автоматическое восстановление через 30 секунд

---

## Retry механизм

- Автоматические повторные попытки при временных ошибках (5xx)
- Максимум 3 попытки
- Экспоненциальная задержка между попытками

