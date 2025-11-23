# Руководство по тестированию сервиса

## Быстрая проверка работоспособности

### 1. Проверка Health Endpoint

**PowerShell:**
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/health" -Method GET
```

**curl:**
```bash
curl http://localhost:8080/health
```

**Ожидаемый результат:** `OK`

### 2. Автоматическое тестирование

#### Windows (PowerShell)
```powershell
.\test-service.ps1
```

#### Linux/Mac (Bash)
```bash
chmod +x test-service.sh
./test-service.sh
```

### 3. Ручное тестирование через curl

#### Создание команды
```bash
curl -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "backend",
    "members": [
      {"user_id": "u1", "username": "Alice", "is_active": true},
      {"user_id": "u2", "username": "Bob", "is_active": true},
      {"user_id": "u3", "username": "Charlie", "is_active": true}
    ]
  }'
```

#### Получение команды
```bash
curl "http://localhost:8080/team/get?team_name=backend"
```

#### Создание Pull Request
```bash
curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001",
    "pull_request_name": "Add search feature",
    "author_id": "u1"
  }'
```

#### Получение PR'ов ревьювера
```bash
curl "http://localhost:8080/users/getReview?user_id=u2"
```

#### Переназначение ревьювера
```bash
curl -X POST http://localhost:8080/pullRequest/reassign \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001",
    "old_user_id": "u2"
  }'
```

#### Деактивация пользователя
```bash
curl -X POST http://localhost:8080/users/setIsActive \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "u2",
    "is_active": false
  }'
```

#### Merge Pull Request
```bash
curl -X POST http://localhost:8080/pullRequest/merge \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001"
  }'
```

## Проверка через Postman/Insomnia

1. Импортируйте `openapi.yaml` в Postman или Insomnia
2. Все эндпоинты будут автоматически доступны
3. Убедитесь, что сервис запущен на `http://localhost:8080`

## Проверка через браузер

Откройте в браузере:
- Health check: http://localhost:8080/health
- Получение команды: http://localhost:8080/team/get?team_name=backend

## Типичные сценарии тестирования

### Сценарий 1: Полный цикл работы с PR

1. Создать команду с 3+ активными пользователями
2. Создать PR от одного из пользователей
3. Проверить, что назначены ревьюверы (до 2)
4. Получить список PR'ов для ревьювера
5. Переназначить одного из ревьюверов
6. Смержить PR
7. Попытаться переназначить ревьювера после merge (должна быть ошибка)

### Сценарий 2: Проверка деактивации пользователя

1. Создать команду
2. Создать PR
3. Деактивировать одного из ревьюверов
4. Попытаться переназначить ревьювера (новый должен быть активным)

### Сценарий 3: Проверка ошибок

1. Попытка создать команду с существующим именем (TEAM_EXISTS)
2. Попытка создать PR с существующим ID (PR_EXISTS)
3. Попытка получить несуществующую команду (NOT_FOUND)
4. Попытка переназначить несуществующего ревьювера (NOT_ASSIGNED)

## Проверка производительности

Для проверки производительности можно использовать Apache Bench или wrk:

```bash
# Проверка health endpoint
ab -n 1000 -c 10 http://localhost:8080/health

# Проверка получения команды
ab -n 1000 -c 10 "http://localhost:8080/team/get?team_name=backend"
```

## Проверка логов

При запуске через docker-compose:
```bash
docker-compose logs -f app
```

При локальном запуске логи выводятся в консоль.

