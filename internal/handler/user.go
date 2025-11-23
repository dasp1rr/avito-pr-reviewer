package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"pr-service/internal/domain"
	"pr-service/internal/usecase"
)

type UserHandler struct {
	userUC *usecase.UserUseCase
}

func NewUserHandler(userUC *usecase.UserUseCase) *UserHandler {
	return &UserHandler{userUC: userUC}
}

func (h *UserHandler) SetIsActive(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID  string `json:"user_id"`
		IsActive bool  `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, err, http.StatusBadRequest)
		return
	}

	slog.Info("Setting user active status", "user_id", req.UserID, "is_active", req.IsActive)
	user, err := h.userUC.SetIsActive(r.Context(), req.UserID, req.IsActive)
	if err != nil {
		writeError(w, r, err, http.StatusInternalServerError)
		return
	}

	slog.Info("User active status updated", "user_id", req.UserID, "is_active", req.IsActive)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user": user,
	})
}

func (h *UserHandler) GetReview(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, r, domain.ErrNotFound, http.StatusBadRequest)
		return
	}

	slog.Debug("Getting reviews for user", "user_id", userID)
	prs, err := h.userUC.GetReviews(r.Context(), userID)
	if err != nil {
		writeError(w, r, err, http.StatusInternalServerError)
		return
	}

	slog.Debug("Reviews retrieved", "user_id", userID, "count", len(prs))
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":       userID,
		"pull_requests": prs,
	})
}

