package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pr-service/internal/app"
	"pr-service/internal/config"
	"pr-service/internal/logger"
)

func main() {
	// Инициализация логгера
	log := logger.New()
	slog.SetDefault(log)

	log.Info("Starting PR Service")

	// Загрузка конфигурации
	cfg := config.Load()

	// Создание и инициализация приложения
	application, err := app.New(cfg)
	if err != nil {
		log.Error("Failed to initialize application", "error", err)
		os.Exit(1)
	}

	// Обработка сигналов для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Запуск сервера в горутине
	errChan := make(chan error, 1)
	go func() {
		if err := application.Run(); err != nil {
			errChan <- err
		}
	}()

	// Ожидание сигнала или ошибки
	select {
	case sig := <-sigChan:
		log.Info("Received signal, shutting down gracefully", "signal", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := application.Shutdown(ctx); err != nil {
			log.Error("Error during shutdown", "error", err)
			os.Exit(1)
		}
		log.Info("Application shut down successfully")
	case err := <-errChan:
		log.Error("Application error", "error", err)
		os.Exit(1)
	}
}
