# Скрипт для запуска всех тестов с проверкой покрытия

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Запуск тестов микросервисов" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

$COVERAGE_THRESHOLD = 30
$failed = $false
$rootDir = Get-Location

# User Service
Write-Host "1. User Service:" -ForegroundColor Yellow
$output = go test ./services/user-service -v -coverprofile=services/user-service/coverage.out 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✅ Тесты прошли" -ForegroundColor Green
    $coverageOutput = go tool cover -func=services/user-service/coverage.out 2>&1
    $totalLine = $coverageOutput | Select-String "total:"
    if ($totalLine) {
        $coverage = [regex]::Match($totalLine, '(\d+\.\d+)%').Groups[1].Value
        $coverageNum = [double]$coverage
        Write-Host "   Покрытие: $coverage%" -ForegroundColor $(if ($coverageNum -ge $COVERAGE_THRESHOLD) { "Green" } else { "Yellow" })
        if ($coverageNum -lt $COVERAGE_THRESHOLD) {
            Write-Host "   ⚠ Покрытие ниже порога $COVERAGE_THRESHOLD%!" -ForegroundColor Red
        }
    }
} else {
    Write-Host "   ❌ Тесты провалились" -ForegroundColor Red
    $failed = $true
}
Write-Host ""

# Task Service
Write-Host "2. Task Service:" -ForegroundColor Yellow
$output = go test ./services/task-service -v -coverprofile=services/task-service/coverage.out 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✅ Тесты прошли" -ForegroundColor Green
    $coverageOutput = go tool cover -func=services/task-service/coverage.out 2>&1
    $totalLine = $coverageOutput | Select-String "total:"
    if ($totalLine) {
        $coverage = [regex]::Match($totalLine, '(\d+\.\d+)%').Groups[1].Value
        $coverageNum = [double]$coverage
        Write-Host "   Покрытие: $coverage%" -ForegroundColor $(if ($coverageNum -ge $COVERAGE_THRESHOLD) { "Green" } else { "Yellow" })
        if ($coverageNum -lt $COVERAGE_THRESHOLD) {
            Write-Host "   ⚠ Покрытие ниже порога $COVERAGE_THRESHOLD%!" -ForegroundColor Red
        }
    }
} else {
    Write-Host "   ❌ Тесты провалились" -ForegroundColor Red
    $failed = $true
}
Write-Host ""

# Notification Service
Write-Host "3. Notification Service:" -ForegroundColor Yellow
$output = go test ./services/notification-service -v -coverprofile=services/notification-service/coverage.out 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✅ Тесты прошли" -ForegroundColor Green
    $coverageOutput = go tool cover -func=services/notification-service/coverage.out 2>&1
    $totalLine = $coverageOutput | Select-String "total:"
    if ($totalLine) {
        $coverage = [regex]::Match($totalLine, '(\d+\.\d+)%').Groups[1].Value
        $coverageNum = [double]$coverage
        Write-Host "   Покрытие: $coverage%" -ForegroundColor $(if ($coverageNum -ge $COVERAGE_THRESHOLD) { "Green" } else { "Yellow" })
        if ($coverageNum -lt $COVERAGE_THRESHOLD) {
            Write-Host "   ⚠ Покрытие ниже порога $COVERAGE_THRESHOLD%!" -ForegroundColor Red
        }
    }
} else {
    Write-Host "   ❌ Тесты провалились" -ForegroundColor Red
    $failed = $true
}
Write-Host ""

# API Gateway
Write-Host "4. API Gateway:" -ForegroundColor Yellow
$output = go test ./services/api-gateway -v -coverprofile=services/api-gateway/coverage.out 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✅ Тесты прошли" -ForegroundColor Green
    Write-Host "   Покрытие: (не требуется)" -ForegroundColor Cyan
} else {
    Write-Host "   ❌ Тесты провалились" -ForegroundColor Red
    $failed = $true
}
Write-Host ""

Write-Host "========================================" -ForegroundColor Cyan
if ($failed) {
    Write-Host "Некоторые тесты провалились!" -ForegroundColor Red
    exit 1
} else {
    Write-Host "Все тесты прошли успешно!" -ForegroundColor Green
    exit 0
}
