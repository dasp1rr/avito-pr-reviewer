package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"pr-service/internal/domain"
	"testing"
)

func TestWriteError(t *testing.T) {
	tests := []struct {
		name           string
		err            error
		statusCode     int
		expectedCode   string
		expectedStatus int
	}{
		{"ErrTeamExists", domain.ErrTeamExists, http.StatusInternalServerError, "TEAM_EXISTS", http.StatusBadRequest},
		{"ErrPRExists", domain.ErrPRExists, http.StatusInternalServerError, "PR_EXISTS", http.StatusConflict},
		{"ErrPRMerged", domain.ErrPRMerged, http.StatusInternalServerError, "PR_MERGED", http.StatusConflict},
		{"ErrNotAssigned", domain.ErrNotAssigned, http.StatusInternalServerError, "NOT_ASSIGNED", http.StatusConflict},
		{"ErrNoCandidate", domain.ErrNoCandidate, http.StatusInternalServerError, "NO_CANDIDATE", http.StatusConflict},
		{"ErrNotFound", domain.ErrNotFound, http.StatusInternalServerError, "NOT_FOUND", http.StatusNotFound},
		{"GenericError", domain.ErrNotFound, http.StatusBadRequest, "NOT_FOUND", http.StatusNotFound},
		{"UnknownError", domain.ErrNotFound, http.StatusInternalServerError, "NOT_FOUND", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test", nil)
			w := httptest.NewRecorder()

			writeError(w, req, tt.err, tt.statusCode)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			var response ErrorResponse
			if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
				t.Fatalf("Failed to decode response: %v", err)
			}

			if response.Error.Code != tt.expectedCode {
				t.Errorf("Expected error code '%s', got '%s'", tt.expectedCode, response.Error.Code)
			}
		})
	}
}

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()

	data := map[string]string{"key": "value"}
	writeJSON(w, http.StatusOK, data)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", w.Header().Get("Content-Type"))
	}

	var result map[string]string
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if result["key"] != "value" {
		t.Errorf("Expected 'value', got '%s'", result["key"])
	}
}

func TestWriteJSONWithStruct(t *testing.T) {
	w := httptest.NewRecorder()

	type TestStruct struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	data := TestStruct{ID: 1, Name: "test"}
	writeJSON(w, http.StatusCreated, data)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, w.Code)
	}

	var result TestStruct
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if result.ID != 1 || result.Name != "test" {
		t.Errorf("Expected {ID: 1, Name: 'test'}, got {ID: %d, Name: '%s'}", result.ID, result.Name)
	}
}

