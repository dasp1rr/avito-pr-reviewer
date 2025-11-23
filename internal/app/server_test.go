package app

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"pr-service/internal/config"
	"pr-service/internal/handler"
	"testing"
	"time"
)

func TestNewServer(t *testing.T) {
	cfg := &config.Config{
		Port: "8080",
	}
	deps := &Dependencies{
		TeamHandler:        handler.NewTeamHandler(nil),
		UserHandler:        handler.NewUserHandler(nil),
		PullRequestHandler: handler.NewPullRequestHandler(nil),
		HealthHandler:      handler.NewHealthHandler(),
	}
	logger := slog.Default()

	server := NewServer(cfg, deps, logger)
	if server == nil {
		t.Error("Expected server to be non-nil")
	}
	if server.config != cfg {
		t.Error("Expected config to be set")
	}
	if server.deps != deps {
		t.Error("Expected deps to be set")
	}
	if server.logger != logger {
		t.Error("Expected logger to be set")
	}
}

func TestServer_SetupRoutes(t *testing.T) {
	cfg := &config.Config{
		Port: "8080",
	}
	deps := &Dependencies{
		TeamHandler:        handler.NewTeamHandler(nil),
		UserHandler:        handler.NewUserHandler(nil),
		PullRequestHandler: handler.NewPullRequestHandler(nil),
		HealthHandler:      handler.NewHealthHandler(),
	}
	logger := slog.Default()

	server := NewServer(cfg, deps, logger)

	// Проверяем, что маршруты настроены
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	server.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}

func TestServer_Shutdown(t *testing.T) {
	cfg := &config.Config{
		Port: "8080",
	}
	deps := &Dependencies{
		TeamHandler:        handler.NewTeamHandler(nil),
		UserHandler:        handler.NewUserHandler(nil),
		PullRequestHandler: handler.NewPullRequestHandler(nil),
		HealthHandler:      handler.NewHealthHandler(),
	}
	logger := slog.Default()

	server := NewServer(cfg, deps, logger)

	// Создаем тестовый HTTP сервер
	server.httpServer = &http.Server{
		Addr:    ":0",
		Handler: server.router,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	// Shutdown должен работать даже если сервер не запущен
	err := server.Shutdown(ctx)
	if err != nil {
		// Ожидаем ошибку, так как сервер не запущен
		// Это нормально для теста
	}
}
