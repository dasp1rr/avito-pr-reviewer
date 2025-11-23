package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"pr-service/internal/domain"
	"pr-service/internal/usecase"
	"testing"
)

func TestPullRequestHandler_CreatePR(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		createPRFunc   func(ctx context.Context, prID, prName, authorID string) (*domain.PullRequest, error)
		expectedStatus int
	}{
		{
			name: "success",
			requestBody: map[string]string{
				"pull_request_id":   "pr1",
				"pull_request_name": "Test PR",
				"author_id":         "author1",
			},
			createPRFunc: func(ctx context.Context, prID, prName, authorID string) (*domain.PullRequest, error) {
				return &domain.PullRequest{
					PullRequestID:     prID,
					PullRequestName:   prName,
					AuthorID:          authorID,
					Status:            domain.PRStatusOpen,
					AssignedReviewers: []string{"reviewer1", "reviewer2"},
				}, nil
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "pr exists",
			requestBody: map[string]string{
				"pull_request_id":   "pr1",
				"pull_request_name": "Test PR",
				"author_id":         "author1",
			},
			createPRFunc: func(ctx context.Context, prID, prName, authorID string) (*domain.PullRequest, error) {
				return nil, domain.ErrPRExists
			},
			expectedStatus: http.StatusConflict,
		},
		{
			name:           "invalid json",
			requestBody:    "invalid json",
			createPRFunc:   nil,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Создаем моки для usecase
			mockPRRepo := &mockPullRequestRepository{}
			mockUserRepo := &mockUserRepository{}
			mockTeamRepo := &mockTeamRepository{}
			
			// Настраиваем моки ДО создания usecase
			if tt.name == "success" {
				mockUserRepo.getByIDFunc = func(ctx context.Context, userID string) (*domain.User, error) {
					return &domain.User{
						UserID:   userID,
						TeamName: "team1",
					}, nil
				}
				mockUserRepo.getActiveByTeamFunc = func(ctx context.Context, teamName string, excludeUserID string) ([]*domain.User, error) {
					return []*domain.User{
						{UserID: "reviewer1", Username: "reviewer1", TeamName: teamName, IsActive: true},
						{UserID: "reviewer2", Username: "reviewer2", TeamName: teamName, IsActive: true},
					}, nil
				}
				mockPRRepo.existsFunc = func(ctx context.Context, prID string) (bool, error) {
					return false, nil
				}
				mockPRRepo.createFunc = func(ctx context.Context, pr *domain.PullRequest) error {
					return nil
				}
			} else if tt.name == "pr exists" {
				mockPRRepo.existsFunc = func(ctx context.Context, prID string) (bool, error) {
					return true, nil
				}
			}
			
			prUC := usecase.NewPullRequestUseCase(mockPRRepo, mockUserRepo, mockTeamRepo)
			handler := NewPullRequestHandler(prUC)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/pullRequest/create", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.CreatePR(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestPullRequestHandler_MergePR(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name: "success",
			requestBody: map[string]string{
				"pull_request_id": "pr1",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid json",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockPRRepo := &mockPullRequestRepository{}
			mockUserRepo := &mockUserRepository{}
			mockTeamRepo := &mockTeamRepository{}
			
			if tt.name == "success" {
				mockPRRepo.getByIDFunc = func(ctx context.Context, prID string) (*domain.PullRequest, error) {
					return &domain.PullRequest{
						PullRequestID: prID,
						Status:        domain.PRStatusOpen,
					}, nil
				}
				mockPRRepo.updateFunc = func(ctx context.Context, pr *domain.PullRequest) error {
					return nil
				}
			}
			
			prUC := usecase.NewPullRequestUseCase(mockPRRepo, mockUserRepo, mockTeamRepo)
			handler := NewPullRequestHandler(prUC)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/pullRequest/merge", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.MergePR(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestPullRequestHandler_ReassignReviewer(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name: "success with old_user_id",
			requestBody: map[string]string{
				"pull_request_id": "pr1",
				"old_user_id":     "reviewer1",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "success with old_reviewer_id",
			requestBody: map[string]string{
				"pull_request_id": "pr1",
				"old_reviewer_id": "reviewer1",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "missing old_user_id",
			requestBody: map[string]string{
				"pull_request_id": "pr1",
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid json",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockPRRepo := &mockPullRequestRepository{}
			mockUserRepo := &mockUserRepository{}
			mockTeamRepo := &mockTeamRepository{}
			
			if tt.name == "success with old_user_id" || tt.name == "success with old_reviewer_id" {
				mockPRRepo.getByIDFunc = func(ctx context.Context, prID string) (*domain.PullRequest, error) {
					return &domain.PullRequest{
						PullRequestID:     prID,
						AuthorID:          "author1",
						Status:            domain.PRStatusOpen,
						AssignedReviewers: []string{"reviewer1", "reviewer2"},
					}, nil
				}
				mockUserRepo.getByIDFunc = func(ctx context.Context, userID string) (*domain.User, error) {
					return &domain.User{
						UserID:   userID,
						TeamName: "team1",
					}, nil
				}
				mockUserRepo.getActiveByTeamForReassignFunc = func(ctx context.Context, teamName string, excludeUserIDs []string) ([]*domain.User, error) {
					return []*domain.User{
						{UserID: "reviewer3", Username: "reviewer3", TeamName: teamName, IsActive: true},
					}, nil
				}
				mockPRRepo.updateFunc = func(ctx context.Context, pr *domain.PullRequest) error {
					return nil
				}
			}
			
			prUC := usecase.NewPullRequestUseCase(mockPRRepo, mockUserRepo, mockTeamRepo)
			handler := NewPullRequestHandler(prUC)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/pullRequest/reassign", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.ReassignReviewer(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestNewPullRequestHandler(t *testing.T) {
	mockPRRepo := &mockPullRequestRepository{}
	mockUserRepo := &mockUserRepository{}
	mockTeamRepo := &mockTeamRepository{}
	prUC := usecase.NewPullRequestUseCase(mockPRRepo, mockUserRepo, mockTeamRepo)
	handler := NewPullRequestHandler(prUC)
	if handler == nil {
		t.Error("Expected handler to be non-nil")
	}
}

