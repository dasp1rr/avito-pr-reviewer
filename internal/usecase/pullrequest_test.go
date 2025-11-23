package usecase

import (
	"context"
	"pr-service/internal/domain"
	"testing"
)

func TestNewPullRequestUseCase(t *testing.T) {
	mockPRRepo := &mockPRRepo{}
	mockUserRepo := &mockUserRepo{}
	mockTeamRepo := &mockTeamRepo{}
	uc := NewPullRequestUseCase(mockPRRepo, mockUserRepo, mockTeamRepo)
	if uc == nil {
		t.Error("Expected usecase to be non-nil")
	}
}

func TestPullRequestUseCase_CreatePR(t *testing.T) {
	tests := []struct {
		name        string
		prID        string
		prName      string
		authorID    string
		existsFunc  func(ctx context.Context, prID string) (bool, error)
		getByIDFunc func(ctx context.Context, userID string) (*domain.User, error)
		getActiveByTeamFunc func(ctx context.Context, teamName string, excludeUserID string) ([]*domain.User, error)
		createFunc  func(ctx context.Context, pr *domain.PullRequest) error
		expectError bool
		expectedErr error
	}{
		{
			name:     "success",
			prID:     "pr1",
			prName:   "Test PR",
			authorID: "author1",
			existsFunc: func(ctx context.Context, prID string) (bool, error) {
				return false, nil
			},
			getByIDFunc: func(ctx context.Context, userID string) (*domain.User, error) {
				return &domain.User{
					UserID:   userID,
					TeamName: "team1",
				}, nil
			},
			getActiveByTeamFunc: func(ctx context.Context, teamName string, excludeUserID string) ([]*domain.User, error) {
				return []*domain.User{
					{UserID: "reviewer1", Username: "reviewer1", TeamName: teamName, IsActive: true},
					{UserID: "reviewer2", Username: "reviewer2", TeamName: teamName, IsActive: true},
				}, nil
			},
			createFunc: func(ctx context.Context, pr *domain.PullRequest) error {
				return nil
			},
			expectError: false,
		},
		{
			name:     "pr exists",
			prID:     "pr1",
			prName:   "Test PR",
			authorID: "author1",
			existsFunc: func(ctx context.Context, prID string) (bool, error) {
				return true, nil
			},
			getByIDFunc: nil,
			getActiveByTeamFunc: nil,
			createFunc: nil,
			expectError: true,
			expectedErr: domain.ErrPRExists,
		},
		{
			name:     "author not found",
			prID:     "pr1",
			prName:   "Test PR",
			authorID: "author1",
			existsFunc: func(ctx context.Context, prID string) (bool, error) {
				return false, nil
			},
			getByIDFunc: func(ctx context.Context, userID string) (*domain.User, error) {
				return nil, domain.ErrNotFound
			},
			getActiveByTeamFunc: nil,
			createFunc: nil,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockPRRepo := &mockPRRepo{
				existsFunc: tt.existsFunc,
				createFunc: tt.createFunc,
			}
			mockUserRepo := &mockUserRepo{
				getByIDFunc:       tt.getByIDFunc,
				getActiveByTeamFunc: tt.getActiveByTeamFunc,
			}
			mockTeamRepo := &mockTeamRepo{}
			uc := NewPullRequestUseCase(mockPRRepo, mockUserRepo, mockTeamRepo)

			pr, err := uc.CreatePR(context.Background(), tt.prID, tt.prName, tt.authorID)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				if tt.expectedErr != nil && err != tt.expectedErr {
					t.Errorf("Expected error %v, got %v", tt.expectedErr, err)
				}
				if pr != nil {
					t.Error("Expected pr to be nil on error")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if pr == nil {
					t.Error("Expected pr to be non-nil")
				}
				if pr != nil {
					if pr.PullRequestID != tt.prID {
						t.Errorf("Expected PR ID %s, got %s", tt.prID, pr.PullRequestID)
					}
					if pr.Status != domain.PRStatusOpen {
						t.Errorf("Expected status %s, got %s", domain.PRStatusOpen, pr.Status)
					}
					if len(pr.AssignedReviewers) == 0 {
						t.Error("Expected at least one reviewer")
					}
				}
			}
		})
	}
}

func TestPullRequestUseCase_MergePR(t *testing.T) {
	tests := []struct {
		name        string
		prID        string
		getByIDFunc func(ctx context.Context, prID string) (*domain.PullRequest, error)
		updateFunc  func(ctx context.Context, pr *domain.PullRequest) error
		expectError bool
	}{
		{
			name: "success",
			prID: "pr1",
			getByIDFunc: func(ctx context.Context, prID string) (*domain.PullRequest, error) {
				return &domain.PullRequest{
					PullRequestID: prID,
					Status:        domain.PRStatusOpen,
				}, nil
			},
			updateFunc: func(ctx context.Context, pr *domain.PullRequest) error {
				return nil
			},
			expectError: false,
		},
		{
			name: "already merged",
			prID: "pr1",
			getByIDFunc: func(ctx context.Context, prID string) (*domain.PullRequest, error) {
				return &domain.PullRequest{
					PullRequestID: prID,
					Status:        domain.PRStatusMerged,
				}, nil
			},
			updateFunc: nil,
			expectError: false,
		},
		{
			name: "pr not found",
			prID: "pr1",
			getByIDFunc: func(ctx context.Context, prID string) (*domain.PullRequest, error) {
				return nil, domain.ErrNotFound
			},
			updateFunc: nil,
			expectError: true,
		},
		{
			name: "update error",
			prID: "pr1",
			getByIDFunc: func(ctx context.Context, prID string) (*domain.PullRequest, error) {
				return &domain.PullRequest{
					PullRequestID: prID,
					Status:        domain.PRStatusOpen,
				}, nil
			},
			updateFunc: func(ctx context.Context, pr *domain.PullRequest) error {
				return domain.ErrNotFound
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockPRRepo := &mockPRRepo{
				getByIDFunc: tt.getByIDFunc,
				updateFunc:  tt.updateFunc,
			}
			mockUserRepo := &mockUserRepo{}
			mockTeamRepo := &mockTeamRepo{}
			uc := NewPullRequestUseCase(mockPRRepo, mockUserRepo, mockTeamRepo)

			pr, err := uc.MergePR(context.Background(), tt.prID)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				if pr != nil {
					t.Error("Expected pr to be nil on error")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if pr == nil {
					t.Error("Expected pr to be non-nil")
				}
				if pr != nil && pr.Status != domain.PRStatusMerged {
					t.Errorf("Expected status %s, got %s", domain.PRStatusMerged, pr.Status)
				}
			}
		})
	}
}

func TestPullRequestUseCase_ReassignReviewer(t *testing.T) {
	tests := []struct {
		name        string
		prID        string
		oldUserID   string
		getByIDFunc func(ctx context.Context, prID string) (*domain.PullRequest, error)
		getUserByIDFunc func(ctx context.Context, userID string) (*domain.User, error)
		getActiveByTeamForReassignFunc func(ctx context.Context, teamName string, excludeUserIDs []string) ([]*domain.User, error)
		updateFunc  func(ctx context.Context, pr *domain.PullRequest) error
		expectError bool
		expectedErr error
	}{
		{
			name:      "success",
			prID:      "pr1",
			oldUserID: "reviewer1",
			getByIDFunc: func(ctx context.Context, prID string) (*domain.PullRequest, error) {
				return &domain.PullRequest{
					PullRequestID:     prID,
					AuthorID:          "author1",
					Status:            domain.PRStatusOpen,
					AssignedReviewers: []string{"reviewer1", "reviewer2"},
				}, nil
			},
			getUserByIDFunc: func(ctx context.Context, userID string) (*domain.User, error) {
				return &domain.User{
					UserID:   userID,
					TeamName: "team1",
				}, nil
			},
			getActiveByTeamForReassignFunc: func(ctx context.Context, teamName string, excludeUserIDs []string) ([]*domain.User, error) {
				return []*domain.User{
					{UserID: "reviewer3", Username: "reviewer3", TeamName: teamName, IsActive: true},
				}, nil
			},
			updateFunc: func(ctx context.Context, pr *domain.PullRequest) error {
				return nil
			},
			expectError: false,
		},
		{
			name:      "pr merged",
			prID:      "pr1",
			oldUserID: "reviewer1",
			getByIDFunc: func(ctx context.Context, prID string) (*domain.PullRequest, error) {
				return &domain.PullRequest{
					PullRequestID: prID,
					Status:        domain.PRStatusMerged,
				}, nil
			},
			getUserByIDFunc: nil,
			getActiveByTeamForReassignFunc: nil,
			updateFunc: nil,
			expectError: true,
			expectedErr: domain.ErrPRMerged,
		},
		{
			name:      "reviewer not assigned",
			prID:      "pr1",
			oldUserID: "reviewer3",
			getByIDFunc: func(ctx context.Context, prID string) (*domain.PullRequest, error) {
				return &domain.PullRequest{
					PullRequestID:     prID,
					Status:            domain.PRStatusOpen,
					AssignedReviewers: []string{"reviewer1", "reviewer2"},
				}, nil
			},
			getUserByIDFunc: nil,
			getActiveByTeamForReassignFunc: nil,
			updateFunc: nil,
			expectError: true,
			expectedErr: domain.ErrNotAssigned,
		},
		{
			name:      "no candidate",
			prID:      "pr1",
			oldUserID: "reviewer1",
			getByIDFunc: func(ctx context.Context, prID string) (*domain.PullRequest, error) {
				return &domain.PullRequest{
					PullRequestID:     prID,
					AuthorID:          "author1",
					Status:            domain.PRStatusOpen,
					AssignedReviewers: []string{"reviewer1", "reviewer2"},
				}, nil
			},
			getUserByIDFunc: func(ctx context.Context, userID string) (*domain.User, error) {
				return &domain.User{
					UserID:   userID,
					TeamName: "team1",
				}, nil
			},
			getActiveByTeamForReassignFunc: func(ctx context.Context, teamName string, excludeUserIDs []string) ([]*domain.User, error) {
				return []*domain.User{}, nil
			},
			updateFunc: nil,
			expectError: true,
			expectedErr: domain.ErrNoCandidate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockPRRepo := &mockPRRepo{
				getByIDFunc: tt.getByIDFunc,
				updateFunc:  tt.updateFunc,
			}
			mockUserRepo := &mockUserRepo{
				getByIDFunc:                     tt.getUserByIDFunc,
				getActiveByTeamForReassignFunc: tt.getActiveByTeamForReassignFunc,
			}
			mockTeamRepo := &mockTeamRepo{}
			uc := NewPullRequestUseCase(mockPRRepo, mockUserRepo, mockTeamRepo)

			pr, replacedBy, err := uc.ReassignReviewer(context.Background(), tt.prID, tt.oldUserID)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				if tt.expectedErr != nil && err != tt.expectedErr {
					t.Errorf("Expected error %v, got %v", tt.expectedErr, err)
				}
				if pr != nil {
					t.Error("Expected pr to be nil on error")
				}
				if replacedBy != "" {
					t.Error("Expected replacedBy to be empty on error")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if pr == nil {
					t.Error("Expected pr to be non-nil")
				}
				if replacedBy == "" {
					t.Error("Expected replacedBy to be non-empty")
				}
			}
		})
	}
}

func TestPullRequestUseCase_SelectReviewers(t *testing.T) {
	uc := &PullRequestUseCase{}

	tests := []struct {
		name       string
		candidates []*domain.User
		maxCount   int
		expected   int
	}{
		{
			name: "enough candidates",
			candidates: []*domain.User{
				{UserID: "user1"},
				{UserID: "user2"},
				{UserID: "user3"},
			},
			maxCount: 2,
			expected: 2,
		},
		{
			name: "not enough candidates",
			candidates: []*domain.User{
				{UserID: "user1"},
			},
			maxCount: 2,
			expected: 1,
		},
		{
			name:       "no candidates",
			candidates: []*domain.User{},
			maxCount:   2,
			expected:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reviewers := uc.selectReviewers(tt.candidates, tt.maxCount)
			if len(reviewers) != tt.expected {
				t.Errorf("Expected %d reviewers, got %d", tt.expected, len(reviewers))
			}
		})
	}
}

