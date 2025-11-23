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

type mockPullRequestRepository struct {
	createFunc         func(ctx context.Context, pr *domain.PullRequest) error
	getByIDFunc        func(ctx context.Context, prID string) (*domain.PullRequest, error)
	updateFunc         func(ctx context.Context, pr *domain.PullRequest) error
	getByReviewerIDFunc func(ctx context.Context, reviewerID string) ([]*domain.PullRequestShort, error)
	existsFunc         func(ctx context.Context, prID string) (bool, error)
}

func (m *mockPullRequestRepository) Create(ctx context.Context, pr *domain.PullRequest) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, pr)
	}
	return nil
}

func (m *mockPullRequestRepository) GetByID(ctx context.Context, prID string) (*domain.PullRequest, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, prID)
	}
	return nil, nil
}

func (m *mockPullRequestRepository) Update(ctx context.Context, pr *domain.PullRequest) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, pr)
	}
	return nil
}

func (m *mockPullRequestRepository) GetByReviewerID(ctx context.Context, reviewerID string) ([]*domain.PullRequestShort, error) {
	if m.getByReviewerIDFunc != nil {
		return m.getByReviewerIDFunc(ctx, reviewerID)
	}
	return nil, nil
}

func (m *mockPullRequestRepository) Exists(ctx context.Context, prID string) (bool, error) {
	if m.existsFunc != nil {
		return m.existsFunc(ctx, prID)
	}
	return false, nil
}

func TestUserHandler_SetIsActive(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		setIsActiveFunc func(ctx context.Context, userID string, isActive bool) error
		getByIDFunc    func(ctx context.Context, userID string) (*domain.User, error)
		expectedStatus int
	}{
		{
			name: "success",
			requestBody: map[string]interface{}{
				"user_id":   "user1",
				"is_active": true,
			},
			setIsActiveFunc: func(ctx context.Context, userID string, isActive bool) error {
				return nil
			},
			getByIDFunc: func(ctx context.Context, userID string) (*domain.User, error) {
				return &domain.User{
					UserID:   userID,
					Username: "testuser",
					IsActive: true,
				}, nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "user not found",
			requestBody: map[string]interface{}{
				"user_id":   "user1",
				"is_active": true,
			},
			setIsActiveFunc: func(ctx context.Context, userID string, isActive bool) error {
				return domain.ErrNotFound
			},
			getByIDFunc: nil,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid json",
			requestBody:    "invalid json",
			setIsActiveFunc: nil,
			getByIDFunc:    nil,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserRepo := &mockUserRepository{
				setIsActiveFunc: tt.setIsActiveFunc,
				getByIDFunc:     tt.getByIDFunc,
			}
			mockPRRepo := &mockPullRequestRepository{}
			userUC := usecase.NewUserUseCase(mockUserRepo, mockPRRepo)
			handler := NewUserHandler(userUC)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/users/setIsActive", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.SetIsActive(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestUserHandler_GetReview(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		getByIDFunc    func(ctx context.Context, userID string) (*domain.User, error)
		getByReviewerIDFunc func(ctx context.Context, reviewerID string) ([]*domain.PullRequestShort, error)
		expectedStatus int
	}{
		{
			name:   "success",
			userID: "user1",
			getByIDFunc: func(ctx context.Context, userID string) (*domain.User, error) {
				return &domain.User{UserID: userID}, nil
			},
			getByReviewerIDFunc: func(ctx context.Context, reviewerID string) ([]*domain.PullRequestShort, error) {
				return []*domain.PullRequestShort{
					{PullRequestID: "pr1", PullRequestName: "PR1", AuthorID: "author1", Status: domain.PRStatusOpen},
				}, nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "user not found",
			userID: "user1",
			getByIDFunc: func(ctx context.Context, userID string) (*domain.User, error) {
				return nil, domain.ErrNotFound
			},
			getByReviewerIDFunc: nil,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "missing user_id",
			userID:         "",
			getByIDFunc:    nil,
			getByReviewerIDFunc: nil,
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserRepo := &mockUserRepository{
				getByIDFunc: tt.getByIDFunc,
			}
			mockPRRepo := &mockPullRequestRepository{
				getByReviewerIDFunc: tt.getByReviewerIDFunc,
			}
			userUC := usecase.NewUserUseCase(mockUserRepo, mockPRRepo)
			handler := NewUserHandler(userUC)

			req := httptest.NewRequest("GET", "/users/getReview?user_id="+tt.userID, nil)
			w := httptest.NewRecorder()

			handler.GetReview(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestNewUserHandler(t *testing.T) {
	mockUserRepo := &mockUserRepository{}
	mockPRRepo := &mockPullRequestRepository{}
	userUC := usecase.NewUserUseCase(mockUserRepo, mockPRRepo)
	handler := NewUserHandler(userUC)
	if handler == nil {
		t.Error("Expected handler to be non-nil")
	}
}

