package logger

import (
	"os"
	"testing"
)

func TestNew(t *testing.T) {
	originalEnv := os.Getenv("ENV")
	defer func() {
		if originalEnv != "" {
			os.Setenv("ENV", originalEnv)
		} else {
			os.Unsetenv("ENV")
		}
	}()

	// Тест с ENV != development (должен быть JSONHandler)
	os.Unsetenv("ENV")
	logger := New()
	if logger == nil {
		t.Error("Expected logger to be non-nil")
	}

	// Тест с ENV = development (должен быть TextHandler)
	os.Setenv("ENV", "development")
	logger = New()
	if logger == nil {
		t.Error("Expected logger to be non-nil")
	}

	// Тест с другим значением ENV
	os.Setenv("ENV", "production")
	logger = New()
	if logger == nil {
		t.Error("Expected logger to be non-nil")
	}
}

