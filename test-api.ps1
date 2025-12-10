# Скрипт для тестирования API в PowerShell

Write-Host "Тестирование Task Management Service API" -ForegroundColor Green
Write-Host ""

# 1. Health Check
Write-Host "1. Health Check:" -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "http://localhost/health" -Method Get
    Write-Host "   Status: $($response.status)" -ForegroundColor Green
} catch {
    Write-Host "   Error: $_" -ForegroundColor Red
}
Write-Host ""

# 2. Создать пользователя
Write-Host "2. Создание пользователя:" -ForegroundColor Yellow
$userBody = @{
    id = "user-123"
    username = "john_doe"
    email = "john@example.com"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "http://localhost/api/users" `
        -Method Post `
        -ContentType "application/json" `
        -Body $userBody
    Write-Host "   User created: $($response.username) (ID: $($response.id))" -ForegroundColor Green
    $userId = $response.id
} catch {
    Write-Host "   Error: $_" -ForegroundColor Red
    $userId = "user-123"
}
Write-Host ""

# 3. Получить пользователя
Write-Host "3. Получение пользователя:" -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "http://localhost/api/users/$userId" -Method Get
    Write-Host "   User: $($response.username) - $($response.email)" -ForegroundColor Green
} catch {
    Write-Host "   Error: $_" -ForegroundColor Red
}
Write-Host ""

# 4. Создать задачу
Write-Host "4. Создание задачи:" -ForegroundColor Yellow
$taskBody = @{
    id = "task-123"
    user_id = $userId
    title = "Complete project"
    description = "Finish the microservices project"
    status = "pending"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "http://localhost/api/tasks" `
        -Method Post `
        -ContentType "application/json" `
        -Body $taskBody
    Write-Host "   Task created: $($response.title) (ID: $($response.id))" -ForegroundColor Green
    $taskId = $response.id
} catch {
    Write-Host "   Error: $_" -ForegroundColor Red
    $taskId = "task-123"
}
Write-Host ""

# 5. Получить задачи пользователя
Write-Host "5. Получение задач пользователя:" -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "http://localhost/api/tasks?user_id=$userId" -Method Get
    Write-Host "   Found $($response.Count) task(s)" -ForegroundColor Green
    foreach ($task in $response) {
        Write-Host "   - $($task.title) [$($task.status)]" -ForegroundColor Cyan
    }
} catch {
    Write-Host "   Error: $_" -ForegroundColor Red
}
Write-Host ""

# 6. Обновить задачу
Write-Host "6. Обновление задачи:" -ForegroundColor Yellow
$updateBody = @{
    title = "Complete project"
    description = "Finish the microservices project"
    status = "in_progress"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "http://localhost/api/tasks/$taskId" `
        -Method Put `
        -ContentType "application/json" `
        -Body $updateBody
    Write-Host "   Task updated: Status changed to $($response.status)" -ForegroundColor Green
} catch {
    Write-Host "   Error: $_" -ForegroundColor Red
}
Write-Host ""

# 7. Отправить уведомление
Write-Host "7. Отправка уведомления:" -ForegroundColor Yellow
$notificationBody = @{
    id = "notif-123"
    user_id = $userId
    message = "Your task is in progress"
    type = "info"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "http://localhost/api/notifications" `
        -Method Post `
        -ContentType "application/json" `
        -Body $notificationBody
    Write-Host "   Notification sent: $($response.message)" -ForegroundColor Green
} catch {
    Write-Host "   Error: $_" -ForegroundColor Red
}
Write-Host ""

Write-Host "Тестирование завершено!" -ForegroundColor Green

