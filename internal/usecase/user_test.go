package usecase

import (
	"context"
	"pr-service/internal/domain"
	"testing"
)

type mockPRRepo struct {
	createFunc         func(ctx context.Context, pr *domain.PullRequest) error
	getByIDFunc        func(ctx context.Context, prID string) (*domain.PullRequest, error)
	updateFunc         func(ctx context.Context, pr *domain.PullRequest) error
	getByReviewerIDFunc func(ctx context.Context, reviewerID string) ([]*domain.PullRequestShort, error)
	existsFunc         func(ctx context.Context, prID string) (bool, error)
}

func (m *mockPRRepo) Create(ctx context.Context, pr *domain.PullRequest) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, pr)
	}
	return nil
}

func (m *mockPRRepo) GetByID(ctx context.Context, prID string) (*domain.PullRequest, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, prID)
	}
	return nil, nil
}

func (m *mockPRRepo) Update(ctx context.Context, pr *domain.PullRequest) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, pr)
	}
	return nil
}

func (m *mockPRRepo) GetByReviewerID(ctx context.Context, reviewerID string) ([]*domain.PullRequestShort, error) {
	if m.getByReviewerIDFunc != nil {
		return m.getByReviewerIDFunc(ctx, reviewerID)
	}
	return nil, nil
}

func (m *mockPRRepo) Exists(ctx context.Context, prID string) (bool, error) {
	if m.existsFunc != nil {
		return m.existsFunc(ctx, prID)
	}
	return false, nil
}

func TestNewUserUseCase(t *testing.T) {
	mockUserRepo := &mockUserRepo{}
	mockPRRepo := &mockPRRepo{}
	uc := NewUserUseCase(mockUserRepo, mockPRRepo)
	if uc == nil {
		t.Error("Expected usecase to be non-nil")
	}
}

func TestUserUseCase_SetIsActive(t *testing.T) {
	tests := []struct {
		name          string
		userID        string
		isActive      bool
		setIsActiveFunc func(ctx context.Context, userID string, isActive bool) error
		getByIDFunc   func(ctx context.Context, userID string) (*domain.User, error)
		expectError   bool
	}{
		{
			name:     "success",
			userID:   "user1",
			isActive: true,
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
			expectError: false,
		},
		{
			name:     "user not found",
			userID:   "user1",
			isActive: true,
			setIsActiveFunc: func(ctx context.Context, userID string, isActive bool) error {
				return domain.ErrNotFound
			},
			getByIDFunc: nil,
			expectError: true,
		},
		{
			name:     "get by id error",
			userID:   "user1",
			isActive: true,
			setIsActiveFunc: func(ctx context.Context, userID string, isActive bool) error {
				return nil
			},
			getByIDFunc: func(ctx context.Context, userID string) (*domain.User, error) {
				return nil, domain.ErrNotFound
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserRepo := &mockUserRepo{
				setIsActiveFunc: tt.setIsActiveFunc,
				getByIDFunc:     tt.getByIDFunc,
			}
			mockPRRepo := &mockPRRepo{}
			uc := NewUserUseCase(mockUserRepo, mockPRRepo)

			user, err := uc.SetIsActive(context.Background(), tt.userID, tt.isActive)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				if user != nil {
					t.Error("Expected user to be nil on error")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if user == nil {
					t.Error("Expected user to be non-nil")
				}
				if user != nil && user.UserID != tt.userID {
					t.Errorf("Expected user ID %s, got %s", tt.userID, user.UserID)
				}
			}
		})
	}
}

func TestUserUseCase_GetReviews(t *testing.T) {
	tests := []struct {
		name          string
		userID        string
		getByIDFunc   func(ctx context.Context, userID string) (*domain.User, error)
		getByReviewerIDFunc func(ctx context.Context, reviewerID string) ([]*domain.PullRequestShort, error)
		expectError   bool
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
					{PullRequestID: "pr2", PullRequestName: "PR2", AuthorID: "author2", Status: domain.PRStatusMerged},
				}, nil
			},
			expectError: false,
		},
		{
			name:   "user not found",
			userID: "user1",
			getByIDFunc: func(ctx context.Context, userID string) (*domain.User, error) {
				return nil, domain.ErrNotFound
			},
			getByReviewerIDFunc: nil,
			expectError: true,
		},
		{
			name:   "get reviews error",
			userID: "user1",
			getByIDFunc: func(ctx context.Context, userID string) (*domain.User, error) {
				return &domain.User{UserID: userID}, nil
			},
			getByReviewerIDFunc: func(ctx context.Context, reviewerID string) ([]*domain.PullRequestShort, error) {
				return nil, domain.ErrNotFound
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserRepo := &mockUserRepo{
				getByIDFunc: tt.getByIDFunc,
			}
			mockPRRepo := &mockPRRepo{
				getByReviewerIDFunc: tt.getByReviewerIDFunc,
			}
			uc := NewUserUseCase(mockUserRepo, mockPRRepo)

			prs, err := uc.GetReviews(context.Background(), tt.userID)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				if prs != nil {
					t.Error("Expected prs to be nil on error")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if prs == nil {
					t.Error("Expected prs to be non-nil")
				}
				if prs != nil && len(prs) != 2 {
					t.Errorf("Expected 2 PRs, got %d", len(prs))
				}
			}
		})
	}
}

