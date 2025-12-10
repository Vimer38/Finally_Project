# Установка и запуск с Docker

## Шаг 1: Установка Docker Desktop

1. **Скачайте Docker Desktop для Windows:**
   - Перейдите на https://www.docker.com/products/docker-desktop/
   - Нажмите "Download for Windows"
   - Скачайте установщик `Docker Desktop Installer.exe`

2. **Установите Docker Desktop:**
   - Запустите установщик
   - Следуйте инструкциям установщика
   - При установке выберите опцию "Use WSL 2 instead of Hyper-V" (если доступно)
   - После установки перезагрузите компьютер

3. **Запустите Docker Desktop:**
   - Найдите Docker Desktop в меню Пуск
   - Запустите приложение
   - Дождитесь полной загрузки (иконка Docker в трее перестанет мигать)

4. **Проверьте установку:**
   ```powershell
   docker --version
   docker-compose --version
   ```

## Шаг 2: Запуск проекта

После установки Docker выполните следующие команды:

### 1. Перейдите в директорию проекта:
```powershell
cd "C:\Users\kiril\OneDrive\Рабочий стол\MIREA\Yandex.GO\finaTask"
```

### 2. Запустите все сервисы:
```powershell
docker-compose up -d
```

Флаг `-d` запускает контейнеры в фоновом режиме.

### 3. Проверьте статус:
```powershell
docker-compose ps
```

Вы должны увидеть все сервисы в статусе "Up" или "Up (healthy)".

### 4. Проверьте логи (опционально):
```powershell
# Все логи
docker-compose logs -f

# Логи конкретного сервиса
docker-compose logs -f user-service
docker-compose logs -f api-gateway
```

### 5. Проверьте работу:
```powershell
# Health check через Nginx (основной endpoint)
curl http://localhost/health

# Или через браузер откройте:
# http://localhost/health
```

## Шаг 3: Тестирование API

После успешного запуска вы можете протестировать API:

### Создать пользователя:
```powershell
curl -X POST http://localhost/api/users `
  -H "Content-Type: application/json" `
  -d '{\"id\":\"user-123\",\"username\":\"john_doe\",\"email\":\"john@example.com\"}'
```

### Создать задачу:
```powershell
curl -X POST http://localhost/api/tasks `
  -H "Content-Type: application/json" `
  -d '{\"id\":\"task-123\",\"user_id\":\"user-123\",\"title\":\"Test task\",\"description\":\"Test description\",\"status\":\"pending\"}'
```

### Получить задачи:
```powershell
curl http://localhost/api/tasks?user_id=user-123
```

## Полезные команды

### Остановить все сервисы:
```powershell
docker-compose down
```

### Остановить и удалить volumes (очистить БД):
```powershell
docker-compose down -v
```

### Пересобрать образы:
```powershell
docker-compose build
```

### Пересобрать и перезапустить:
```powershell
docker-compose up -d --build
```

### Просмотр использования ресурсов:
```powershell
docker stats
```

### Очистка неиспользуемых ресурсов:
```powershell
docker system prune -a
```

## Устранение проблем

### Порт уже занят
Если порт 80 занят, измените в `docker-compose.yml`:
```yaml
nginx:
  ports:
    - "8080:80"  # Вместо "80:80"
```
Тогда API будет доступен на `http://localhost:8080`

### WSL 2 не установлен
Если Docker требует WSL 2:
1. Установите WSL 2: https://docs.microsoft.com/windows/wsl/install
2. Или используйте Docker Desktop с Hyper-V

### Проблемы с правами
Запустите PowerShell от имени администратора

### Контейнеры не запускаются
Проверьте логи:
```powershell
docker-compose logs
```

## Структура портов

- **80** - Nginx (единственный открытый порт)
- **8080** - API Gateway (внутренний)
- **8081** - User Service (внутренний)
- **8082** - Task Service (внутренний)
- **8083** - Notification Service (внутренний)
- **5432** - PostgreSQL (внутренний, но проброшен для отладки)
- **6379** - Redis (внутренний, но проброшен для отладки)
- **9092** - Kafka (внутренний, но проброшен для отладки)

## Что происходит при запуске

1. Запускается PostgreSQL и создается БД `taskdb`
2. Запускается Redis для кэширования
3. Запускается Zookeeper и Kafka для асинхронных сообщений
4. Запускаются микросервисы (User, Task, Notification)
5. Запускается API Gateway
6. Запускается Nginx как reverse proxy

Все сервисы автоматически создают необходимые таблицы при первом запуске.



