package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"pr-service/internal/domain"
	"pr-service/internal/usecase"
)

type PullRequestHandler struct {
	prUC *usecase.PullRequestUseCase
}

func NewPullRequestHandler(prUC *usecase.PullRequestUseCase) *PullRequestHandler {
	return &PullRequestHandler{prUC: prUC}
}

func (h *PullRequestHandler) CreatePR(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID   string `json:"pull_request_id"`
		PullRequestName string `json:"pull_request_name"`
		AuthorID        string `json:"author_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, err, http.StatusBadRequest)
		return
	}

	slog.Info("Creating pull request",
		"pull_request_id", req.PullRequestID,
		"author_id", req.AuthorID)
	pr, err := h.prUC.CreatePR(r.Context(), req.PullRequestID, req.PullRequestName, req.AuthorID)
	if err != nil {
		writeError(w, r, err, http.StatusInternalServerError)
		return
	}

	slog.Info("Pull request created",
		"pull_request_id", req.PullRequestID,
		"reviewers_count", len(pr.AssignedReviewers))
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"pr": pr,
	})
}

func (h *PullRequestHandler) MergePR(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID string `json:"pull_request_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, err, http.StatusBadRequest)
		return
	}

	slog.Info("Merging pull request", "pull_request_id", req.PullRequestID)
	pr, err := h.prUC.MergePR(r.Context(), req.PullRequestID)
	if err != nil {
		writeError(w, r, err, http.StatusInternalServerError)
		return
	}

	slog.Info("Pull request merged", "pull_request_id", req.PullRequestID)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"pr": pr,
	})
}

func (h *PullRequestHandler) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID string `json:"pull_request_id"`
		OldUserID     string `json:"old_user_id"`
		OldReviewerID string `json:"old_reviewer_id"` // поддержка обоих вариантов из примера
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, err, http.StatusBadRequest)
		return
	}

	oldUserID := req.OldUserID
	if oldUserID == "" {
		oldUserID = req.OldReviewerID
	}
	if oldUserID == "" {
		writeError(w, r, domain.ErrNotFound, http.StatusBadRequest)
		return
	}

	slog.Info("Reassigning reviewer",
		"pull_request_id", req.PullRequestID,
		"old_user_id", oldUserID)
	pr, replacedBy, err := h.prUC.ReassignReviewer(r.Context(), req.PullRequestID, oldUserID)
	if err != nil {
		writeError(w, r, err, http.StatusInternalServerError)
		return
	}

	slog.Info("Reviewer reassigned",
		"pull_request_id", req.PullRequestID,
		"old_user_id", oldUserID,
		"new_user_id", replacedBy)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"pr":         pr,
		"replaced_by": replacedBy,
	})
}

