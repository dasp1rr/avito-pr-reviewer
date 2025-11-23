# Скрипт для очистки и пересборки Docker образа

Write-Host "Остановка контейнеров..." -ForegroundColor Yellow
docker-compose down

Write-Host "Удаление поврежденного образа..." -ForegroundColor Yellow
docker rmi pr-service-app -f 2>$null
docker rmi pr-service-app:latest -f 2>$null

Write-Host "Очистка неиспользуемых образов..." -ForegroundColor Yellow
docker image prune -f

Write-Host "Пересборка и запуск..." -ForegroundColor Green
docker-compose build --no-cache
docker-compose up

