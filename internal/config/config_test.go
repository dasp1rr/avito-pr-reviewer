package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	// Сохраняем оригинальные значения
	originalEnv := make(map[string]string)
	envVars := []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSL_MODE", "PORT"}
	for _, key := range envVars {
		originalEnv[key] = os.Getenv(key)
		os.Unsetenv(key)
	}
	defer func() {
		// Восстанавливаем оригинальные значения
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			} else {
				os.Unsetenv(key)
			}
		}
	}()

	cfg := Load()

	// Проверяем значения по умолчанию
	if cfg.DBHost != "localhost" {
		t.Errorf("Expected DBHost to be 'localhost', got %s", cfg.DBHost)
	}
	if cfg.DBPort != "5432" {
		t.Errorf("Expected DBPort to be '5432', got %s", cfg.DBPort)
	}
	if cfg.DBUser != "postgres" {
		t.Errorf("Expected DBUser to be 'postgres', got %s", cfg.DBUser)
	}
	if cfg.DBPassword != "postgres" {
		t.Errorf("Expected DBPassword to be 'postgres', got %s", cfg.DBPassword)
	}
	if cfg.DBName != "pr_service" {
		t.Errorf("Expected DBName to be 'pr_service', got %s", cfg.DBName)
	}
	if cfg.DBSSLMode != "disable" {
		t.Errorf("Expected DBSSLMode to be 'disable', got %s", cfg.DBSSLMode)
	}
	if cfg.Port != "8080" {
		t.Errorf("Expected Port to be '8080', got %s", cfg.Port)
	}
}

func TestLoadWithEnvVars(t *testing.T) {
	// Сохраняем оригинальные значения
	originalEnv := make(map[string]string)
	envVars := []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSL_MODE", "PORT"}
	for _, key := range envVars {
		originalEnv[key] = os.Getenv(key)
	}
	defer func() {
		// Восстанавливаем оригинальные значения
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			} else {
				os.Unsetenv(key)
			}
		}
	}()

	// Устанавливаем тестовые значения
	os.Setenv("DB_HOST", "testhost")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_USER", "testuser")
	os.Setenv("DB_PASSWORD", "testpass")
	os.Setenv("DB_NAME", "testdb")
	os.Setenv("DB_SSL_MODE", "require")
	os.Setenv("PORT", "9090")

	cfg := Load()

	if cfg.DBHost != "testhost" {
		t.Errorf("Expected DBHost to be 'testhost', got %s", cfg.DBHost)
	}
	if cfg.DBPort != "5433" {
		t.Errorf("Expected DBPort to be '5433', got %s", cfg.DBPort)
	}
	if cfg.DBUser != "testuser" {
		t.Errorf("Expected DBUser to be 'testuser', got %s", cfg.DBUser)
	}
	if cfg.DBPassword != "testpass" {
		t.Errorf("Expected DBPassword to be 'testpass', got %s", cfg.DBPassword)
	}
	if cfg.DBName != "testdb" {
		t.Errorf("Expected DBName to be 'testdb', got %s", cfg.DBName)
	}
	if cfg.DBSSLMode != "require" {
		t.Errorf("Expected DBSSLMode to be 'require', got %s", cfg.DBSSLMode)
	}
	if cfg.Port != "9090" {
		t.Errorf("Expected Port to be '9090', got %s", cfg.Port)
	}
}

func TestGetEnv(t *testing.T) {
	originalValue := os.Getenv("TEST_VAR")
	defer func() {
		if originalValue != "" {
			os.Setenv("TEST_VAR", originalValue)
		} else {
			os.Unsetenv("TEST_VAR")
		}
	}()

	// Тест с отсутствующей переменной
	os.Unsetenv("TEST_VAR")
	result := getEnv("TEST_VAR", "default")
	if result != "default" {
		t.Errorf("Expected 'default', got %s", result)
	}

	// Тест с установленной переменной
	os.Setenv("TEST_VAR", "testvalue")
	result = getEnv("TEST_VAR", "default")
	if result != "testvalue" {
		t.Errorf("Expected 'testvalue', got %s", result)
	}
}

