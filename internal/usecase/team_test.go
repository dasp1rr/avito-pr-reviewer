package usecase

import (
	"context"
	"pr-service/internal/domain"
	"testing"
)

type mockTeamRepo struct {
	createFunc  func(ctx context.Context, team *domain.Team) error
	getByNameFunc func(ctx context.Context, teamName string) (*domain.Team, error)
	existsFunc  func(ctx context.Context, teamName string) (bool, error)
}

func (m *mockTeamRepo) Create(ctx context.Context, team *domain.Team) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, team)
	}
	return nil
}

func (m *mockTeamRepo) GetByName(ctx context.Context, teamName string) (*domain.Team, error) {
	if m.getByNameFunc != nil {
		return m.getByNameFunc(ctx, teamName)
	}
	return nil, nil
}

func (m *mockTeamRepo) Exists(ctx context.Context, teamName string) (bool, error) {
	if m.existsFunc != nil {
		return m.existsFunc(ctx, teamName)
	}
	return false, nil
}

type mockUserRepo struct {
	createOrUpdateFunc func(ctx context.Context, user *domain.User) error
	getByIDFunc       func(ctx context.Context, userID string) (*domain.User, error)
	setIsActiveFunc   func(ctx context.Context, userID string, isActive bool) error
	getActiveByTeamFunc func(ctx context.Context, teamName string, excludeUserID string) ([]*domain.User, error)
	getActiveByTeamForReassignFunc func(ctx context.Context, teamName string, excludeUserIDs []string) ([]*domain.User, error)
}

func (m *mockUserRepo) CreateOrUpdate(ctx context.Context, user *domain.User) error {
	if m.createOrUpdateFunc != nil {
		return m.createOrUpdateFunc(ctx, user)
	}
	return nil
}

func (m *mockUserRepo) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserRepo) SetIsActive(ctx context.Context, userID string, isActive bool) error {
	if m.setIsActiveFunc != nil {
		return m.setIsActiveFunc(ctx, userID, isActive)
	}
	return nil
}

func (m *mockUserRepo) GetActiveByTeam(ctx context.Context, teamName string, excludeUserID string) ([]*domain.User, error) {
	if m.getActiveByTeamFunc != nil {
		return m.getActiveByTeamFunc(ctx, teamName, excludeUserID)
	}
	return nil, nil
}

func (m *mockUserRepo) GetActiveByTeamForReassign(ctx context.Context, teamName string, excludeUserIDs []string) ([]*domain.User, error) {
	if m.getActiveByTeamForReassignFunc != nil {
		return m.getActiveByTeamForReassignFunc(ctx, teamName, excludeUserIDs)
	}
	return nil, nil
}

func TestNewTeamUseCase(t *testing.T) {
	mockTeamRepo := &mockTeamRepo{}
	mockUserRepo := &mockUserRepo{}
	uc := NewTeamUseCase(mockTeamRepo, mockUserRepo)
	if uc == nil {
		t.Error("Expected usecase to be non-nil")
	}
}

func TestTeamUseCase_CreateTeam(t *testing.T) {
	tests := []struct {
		name        string
		team        *domain.Team
		existsFunc  func(ctx context.Context, teamName string) (bool, error)
		createFunc  func(ctx context.Context, team *domain.Team) error
		expectError bool
		expectedErr error
	}{
		{
			name: "success",
			team: &domain.Team{
				TeamName: "team1",
				Members:  []domain.TeamMember{{UserID: "user1", Username: "user1", IsActive: true}},
			},
			existsFunc: func(ctx context.Context, teamName string) (bool, error) {
				return false, nil
			},
			createFunc: func(ctx context.Context, team *domain.Team) error {
				return nil
			},
			expectError: false,
		},
		{
			name: "team exists",
			team: &domain.Team{
				TeamName: "team1",
			},
			existsFunc: func(ctx context.Context, teamName string) (bool, error) {
				return true, nil
			},
			createFunc: nil,
			expectError: true,
			expectedErr: domain.ErrTeamExists,
		},
		{
			name: "exists error",
			team: &domain.Team{
				TeamName: "team1",
			},
			existsFunc: func(ctx context.Context, teamName string) (bool, error) {
				return false, domain.ErrNotFound
			},
			createFunc: nil,
			expectError: true,
		},
		{
			name: "create error",
			team: &domain.Team{
				TeamName: "team1",
			},
			existsFunc: func(ctx context.Context, teamName string) (bool, error) {
				return false, nil
			},
			createFunc: func(ctx context.Context, team *domain.Team) error {
				return domain.ErrNotFound
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockTeamRepo := &mockTeamRepo{
				existsFunc: tt.existsFunc,
				createFunc: tt.createFunc,
			}
			mockUserRepo := &mockUserRepo{}
			uc := NewTeamUseCase(mockTeamRepo, mockUserRepo)

			err := uc.CreateTeam(context.Background(), tt.team)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				if tt.expectedErr != nil && err != tt.expectedErr {
					t.Errorf("Expected error %v, got %v", tt.expectedErr, err)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

func TestTeamUseCase_GetTeam(t *testing.T) {
	tests := []struct {
		name        string
		teamName    string
		getByNameFunc func(ctx context.Context, teamName string) (*domain.Team, error)
		expectError bool
	}{
		{
			name:     "success",
			teamName: "team1",
			getByNameFunc: func(ctx context.Context, teamName string) (*domain.Team, error) {
				return &domain.Team{
					TeamName: teamName,
					Members:  []domain.TeamMember{{UserID: "user1", Username: "user1", IsActive: true}},
				}, nil
			},
			expectError: false,
		},
		{
			name:     "not found",
			teamName: "team1",
			getByNameFunc: func(ctx context.Context, teamName string) (*domain.Team, error) {
				return nil, domain.ErrNotFound
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockTeamRepo := &mockTeamRepo{
				getByNameFunc: tt.getByNameFunc,
			}
			mockUserRepo := &mockUserRepo{}
			uc := NewTeamUseCase(mockTeamRepo, mockUserRepo)

			team, err := uc.GetTeam(context.Background(), tt.teamName)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				if team != nil {
					t.Error("Expected team to be nil on error")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if team == nil {
					t.Error("Expected team to be non-nil")
				}
				if team != nil && team.TeamName != tt.teamName {
					t.Errorf("Expected team name %s, got %s", tt.teamName, team.TeamName)
				}
			}
		})
	}
}

