package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"pr-service/internal/domain"
)

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, r *http.Request, err error, statusCode int) {
	code := "INTERNAL_ERROR"
	message := err.Error()

	switch err {
	case domain.ErrTeamExists:
		code = "TEAM_EXISTS"
		message = "team_name already exists"
		statusCode = http.StatusBadRequest
	case domain.ErrPRExists:
		code = "PR_EXISTS"
		message = "PR id already exists"
		statusCode = http.StatusConflict
	case domain.ErrPRMerged:
		code = "PR_MERGED"
		message = "cannot reassign on merged PR"
		statusCode = http.StatusConflict
	case domain.ErrNotAssigned:
		code = "NOT_ASSIGNED"
		message = "reviewer is not assigned to this PR"
		statusCode = http.StatusConflict
	case domain.ErrNoCandidate:
		code = "NO_CANDIDATE"
		message = "no active replacement candidate in team"
		statusCode = http.StatusConflict
	case domain.ErrNotFound:
		code = "NOT_FOUND"
		message = "resource not found"
		statusCode = http.StatusNotFound
	}

	if statusCode >= 500 {
		slog.Error("Internal server error",
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
			"status", statusCode)
	} else if statusCode >= 400 {
		slog.Warn("Client error",
			"method", r.Method,
			"path", r.URL.Path,
			"error_code", code,
			"status", statusCode)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
