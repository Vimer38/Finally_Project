# Упрощенный скрипт для запуска тестов

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Запуск тестов микросервисов" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

$failed = $false
$rootDir = Get-Location

# User Service
Write-Host "1. User Service:" -ForegroundColor Yellow
Set-Location "$rootDir\services\user-service"
$output = go test -v -coverprofile=coverage.out 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✅ Тесты прошли" -ForegroundColor Green
    $coverage = go tool cover -func=coverage.out 2>&1 | Select-String "total:" | ForEach-Object { [regex]::Match($_, '(\d+\.\d+)%').Groups[1].Value }
    if ($coverage) {
        $coverageNum = [double]$coverage
        Write-Host "   Покрытие: $coverage%" -ForegroundColor $(if ($coverageNum -ge 30) { "Green" } else { "Yellow" })
        if ($coverageNum -lt 30) {
            Write-Host "   ⚠ Покрытие ниже 30%!" -ForegroundColor Red
        }
    }
} else {
    Write-Host "   ❌ Тесты провалились" -ForegroundColor Red
    $failed = $true
}
Write-Host ""

# Task Service
Write-Host "2. Task Service:" -ForegroundColor Yellow
Set-Location "$rootDir\services\task-service"
$output = go test -v -coverprofile=coverage.out 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✅ Тесты прошли" -ForegroundColor Green
    $coverage = go tool cover -func=coverage.out 2>&1 | Select-String "total:" | ForEach-Object { [regex]::Match($_, '(\d+\.\d+)%').Groups[1].Value }
    if ($coverage) {
        $coverageNum = [double]$coverage
        Write-Host "   Покрытие: $coverage%" -ForegroundColor $(if ($coverageNum -ge 30) { "Green" } else { "Yellow" })
        if ($coverageNum -lt 30) {
            Write-Host "   ⚠ Покрытие ниже 30%!" -ForegroundColor Red
        }
    }
} else {
    Write-Host "   ❌ Тесты провалились" -ForegroundColor Red
    $failed = $true
}
Write-Host ""

# Notification Service
Write-Host "3. Notification Service:" -ForegroundColor Yellow
Set-Location "$rootDir\services\notification-service"
$output = go test -v -coverprofile=coverage.out 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✅ Тесты прошли" -ForegroundColor Green
    $coverage = go tool cover -func=coverage.out 2>&1 | Select-String "total:" | ForEach-Object { [regex]::Match($_, '(\d+\.\d+)%').Groups[1].Value }
    if ($coverage) {
        $coverageNum = [double]$coverage
        Write-Host "   Покрытие: $coverage%" -ForegroundColor $(if ($coverageNum -ge 30) { "Green" } else { "Yellow" })
        if ($coverageNum -lt 30) {
            Write-Host "   ⚠ Покрытие ниже 30%!" -ForegroundColor Red
        }
    }
} else {
    Write-Host "   ❌ Тесты провалились" -ForegroundColor Red
    $failed = $true
}
Write-Host ""

# API Gateway
Write-Host "4. API Gateway:" -ForegroundColor Yellow
Set-Location "$rootDir\services\api-gateway"
$output = go test -v -coverprofile=coverage.out 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✅ Тесты прошли" -ForegroundColor Green
    Write-Host "   Покрытие: (не требуется)" -ForegroundColor Cyan
} else {
    Write-Host "   ❌ Тесты провалились" -ForegroundColor Red
    $failed = $true
}
Write-Host ""

Set-Location $rootDir

Write-Host "========================================" -ForegroundColor Cyan
if ($failed) {
    Write-Host "Некоторые тесты провалились!" -ForegroundColor Red
    exit 1
} else {
    Write-Host "Все тесты прошли успешно!" -ForegroundColor Green
    exit 0
}

