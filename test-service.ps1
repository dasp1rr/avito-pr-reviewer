# Скрипт для проверки работоспособности PR Service
# Использование: .\test-service.ps1 [base_url]
# По умолчанию: http://localhost:8080

param(
    [string]$BaseUrl = "http://localhost:8080"
)

$ErrorActionPreference = "Continue"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Тестирование PR Service" -ForegroundColor Cyan
Write-Host "Base URL: $BaseUrl" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Функция для выполнения запроса
function Test-Endpoint {
    param(
        [string]$Method,
        [string]$Url,
        [string]$Body = $null,
        [string]$Description
    )
    
    Write-Host "[TEST] $Description" -ForegroundColor Yellow
    Write-Host "  $Method $Url" -ForegroundColor Gray
    
    try {
        $headers = @{
            "Content-Type" = "application/json"
        }
        
        if ($Body) {
            $response = Invoke-RestMethod -Uri $Url -Method $Method -Headers $headers -Body $Body -ErrorAction Stop
        } else {
            $response = Invoke-RestMethod -Uri $Url -Method $Method -Headers $headers -ErrorAction Stop
        }
        
        Write-Host "  [OK] Status: Success" -ForegroundColor Green
        $response | ConvertTo-Json -Depth 10 | Write-Host -ForegroundColor DarkGreen
        Write-Host ""
        return $response
    } catch {
        $statusCode = $_.Exception.Response.StatusCode.value__
        $errorBody = $_.ErrorDetails.Message
        Write-Host "  [ERROR] Status: $statusCode" -ForegroundColor Red
        if ($errorBody) {
            Write-Host "  $errorBody" -ForegroundColor Red
        }
        Write-Host ""
        return $null
    }
}

# 1. Проверка Health
Write-Host "=== 1. Health Check ===" -ForegroundColor Magenta
Test-Endpoint -Method "GET" -Url "$BaseUrl/health" -Description "Health check"

# 2. Создание команды
Write-Host "=== 2. Создание команды ===" -ForegroundColor Magenta
$teamBody = @{
    team_name = "backend"
    members = @(
        @{
            user_id = "u1"
            username = "Alice"
            is_active = $true
        },
        @{
            user_id = "u2"
            username = "Bob"
            is_active = $true
        },
        @{
            user_id = "u3"
            username = "Charlie"
            is_active = $true
        }
    )
} | ConvertTo-Json -Depth 10

$teamResponse = Test-Endpoint -Method "POST" -Url "$BaseUrl/team/add" -Body $teamBody -Description "Создание команды 'backend'"

# 3. Получение команды
Write-Host "=== 3. Получение команды ===" -ForegroundColor Magenta
Test-Endpoint -Method "GET" -Url "$BaseUrl/team/get?team_name=backend" -Description "Получение команды 'backend'"

# 4. Создание PR
Write-Host "=== 4. Создание Pull Request ===" -ForegroundColor Magenta
$prBody = @{
    pull_request_id = "pr-1001"
    pull_request_name = "Add search feature"
    author_id = "u1"
} | ConvertTo-Json

$prResponse = Test-Endpoint -Method "POST" -Url "$BaseUrl/pullRequest/create" -Body $prBody -Description "Создание PR pr-1001"

# 5. Получение PR'ов ревьювера
Write-Host "=== 5. Получение PR'ов ревьювера ===" -ForegroundColor Magenta
if ($prResponse -and $prResponse.pr.assigned_reviewers.Count -gt 0) {
    $reviewerId = $prResponse.pr.assigned_reviewers[0]
    Test-Endpoint -Method "GET" -Url "$BaseUrl/users/getReview?user_id=$reviewerId" -Description "Получение PR'ов для ревьювера $reviewerId"
}

# 6. Переназначение ревьювера
Write-Host "=== 6. Переназначение ревьювера ===" -ForegroundColor Magenta
if ($prResponse -and $prResponse.pr.assigned_reviewers.Count -gt 0) {
    $oldReviewerId = $prResponse.pr.assigned_reviewers[0]
    $reassignBody = @{
        pull_request_id = "pr-1001"
        old_user_id = $oldReviewerId
    } | ConvertTo-Json
    
    Test-Endpoint -Method "POST" -Url "$BaseUrl/pullRequest/reassign" -Body $reassignBody -Description "Переназначение ревьювера $oldReviewerId"
}

# 7. Деактивация пользователя
Write-Host "=== 7. Деактивация пользователя ===" -ForegroundColor Magenta
$deactivateBody = @{
    user_id = "u2"
    is_active = $false
} | ConvertTo-Json

Test-Endpoint -Method "POST" -Url "$BaseUrl/users/setIsActive" -Body $deactivateBody -Description "Деактивация пользователя u2"

# 8. Merge PR
Write-Host "=== 8. Merge Pull Request ===" -ForegroundColor Magenta
$mergeBody = @{
    pull_request_id = "pr-1001"
} | ConvertTo-Json

Test-Endpoint -Method "POST" -Url "$BaseUrl/pullRequest/merge" -Body $mergeBody -Description "Merge PR pr-1001"

# 9. Попытка переназначения после merge (должна вернуть ошибку)
Write-Host "=== 9. Попытка переназначения после merge (ожидается ошибка) ===" -ForegroundColor Magenta
$reassignAfterMergeBody = @{
    pull_request_id = "pr-1001"
    old_user_id = "u3"
} | ConvertTo-Json

Test-Endpoint -Method "POST" -Url "$BaseUrl/pullRequest/reassign" -Body $reassignAfterMergeBody -Description "Попытка переназначения после merge (должна вернуть PR_MERGED)"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Тестирование завершено!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

