#!/bin/bash
# Скрипт для проверки работоспособности PR Service
# Использование: ./test-service.sh [base_url]
# По умолчанию: http://localhost:8080

BASE_URL="${1:-http://localhost:8080}"

echo "========================================"
echo "Тестирование PR Service"
echo "Base URL: $BASE_URL"
echo "========================================"
echo ""

# Функция для выполнения запроса
test_endpoint() {
    local method=$1
    local url=$2
    local body=$3
    local description=$4
    
    echo "[TEST] $description"
    echo "  $method $url"
    
    if [ -n "$body" ]; then
        response=$(curl -s -w "\n%{http_code}" -X "$method" \
            -H "Content-Type: application/json" \
            -d "$body" \
            "$url")
    else
        response=$(curl -s -w "\n%{http_code}" -X "$method" \
            -H "Content-Type: application/json" \
            "$url")
    fi
    
    http_code=$(echo "$response" | tail -n1)
    body_response=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -ge 200 ] && [ "$http_code" -lt 300 ]; then
        echo "  [OK] Status: $http_code"
        echo "$body_response" | jq '.' 2>/dev/null || echo "$body_response"
        echo ""
        echo "$body_response"
    else
        echo "  [ERROR] Status: $http_code"
        echo "$body_response" | jq '.' 2>/dev/null || echo "$body_response"
        echo ""
    fi
}

# 1. Проверка Health
echo "=== 1. Health Check ==="
test_endpoint "GET" "$BASE_URL/health" "" "Health check"

# 2. Создание команды
echo "=== 2. Создание команды ==="
TEAM_BODY='{
  "team_name": "backend",
  "members": [
    {
      "user_id": "u1",
      "username": "Alice",
      "is_active": true
    },
    {
      "user_id": "u2",
      "username": "Bob",
      "is_active": true
    },
    {
      "user_id": "u3",
      "username": "Charlie",
      "is_active": true
    }
  ]
}'

TEAM_RESPONSE=$(test_endpoint "POST" "$BASE_URL/team/add" "$TEAM_BODY" "Создание команды 'backend'")

# 3. Получение команды
echo "=== 3. Получение команды ==="
test_endpoint "GET" "$BASE_URL/team/get?team_name=backend" "" "Получение команды 'backend'"

# 4. Создание PR
echo "=== 4. Создание Pull Request ==="
PR_BODY='{
  "pull_request_id": "pr-1001",
  "pull_request_name": "Add search feature",
  "author_id": "u1"
}'

PR_RESPONSE=$(test_endpoint "POST" "$BASE_URL/pullRequest/create" "$PR_BODY" "Создание PR pr-1001")

# 5. Получение PR'ов ревьювера
echo "=== 5. Получение PR'ов ревьювера ==="
REVIEWER_ID=$(echo "$PR_RESPONSE" | jq -r '.pr.assigned_reviewers[0]' 2>/dev/null)
if [ -n "$REVIEWER_ID" ] && [ "$REVIEWER_ID" != "null" ]; then
    test_endpoint "GET" "$BASE_URL/users/getReview?user_id=$REVIEWER_ID" "" "Получение PR'ов для ревьювера $REVIEWER_ID"
fi

# 6. Переназначение ревьювера
echo "=== 6. Переназначение ревьювера ==="
OLD_REVIEWER_ID=$(echo "$PR_RESPONSE" | jq -r '.pr.assigned_reviewers[0]' 2>/dev/null)
if [ -n "$OLD_REVIEWER_ID" ] && [ "$OLD_REVIEWER_ID" != "null" ]; then
    REASSIGN_BODY=$(jq -n \
        --arg pr_id "pr-1001" \
        --arg old_id "$OLD_REVIEWER_ID" \
        '{pull_request_id: $pr_id, old_user_id: $old_id}')
    
    test_endpoint "POST" "$BASE_URL/pullRequest/reassign" "$REASSIGN_BODY" "Переназначение ревьювера $OLD_REVIEWER_ID"
fi

# 7. Деактивация пользователя
echo "=== 7. Деактивация пользователя ==="
DEACTIVATE_BODY='{
  "user_id": "u2",
  "is_active": false
}'

test_endpoint "POST" "$BASE_URL/users/setIsActive" "$DEACTIVATE_BODY" "Деактивация пользователя u2"

# 8. Merge PR
echo "=== 8. Merge Pull Request ==="
MERGE_BODY='{
  "pull_request_id": "pr-1001"
}'

test_endpoint "POST" "$BASE_URL/pullRequest/merge" "$MERGE_BODY" "Merge PR pr-1001"

# 9. Попытка переназначения после merge (должна вернуть ошибку)
echo "=== 9. Попытка переназначения после merge (ожидается ошибка) ==="
REASSIGN_AFTER_MERGE_BODY='{
  "pull_request_id": "pr-1001",
  "old_user_id": "u3"
}'

test_endpoint "POST" "$BASE_URL/pullRequest/reassign" "$REASSIGN_AFTER_MERGE_BODY" "Попытка переназначения после merge (должна вернуть PR_MERGED)"

echo "========================================"
echo "Тестирование завершено!"
echo "========================================"

