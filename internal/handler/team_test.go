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

type mockTeamRepository struct {
	createFunc  func(ctx context.Context, team *domain.Team) error
	getByNameFunc func(ctx context.Context, teamName string) (*domain.Team, error)
	existsFunc  func(ctx context.Context, teamName string) (bool, error)
}

func (m *mockTeamRepository) Create(ctx context.Context, team *domain.Team) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, team)
	}
	return nil
}

func (m *mockTeamRepository) GetByName(ctx context.Context, teamName string) (*domain.Team, error) {
	if m.getByNameFunc != nil {
		return m.getByNameFunc(ctx, teamName)
	}
	return nil, nil
}

func (m *mockTeamRepository) Exists(ctx context.Context, teamName string) (bool, error) {
	if m.existsFunc != nil {
		return m.existsFunc(ctx, teamName)
	}
	return false, nil
}

type mockUserRepository struct {
	createOrUpdateFunc func(ctx context.Context, user *domain.User) error
	getByIDFunc       func(ctx context.Context, userID string) (*domain.User, error)
	setIsActiveFunc   func(ctx context.Context, userID string, isActive bool) error
	getActiveByTeamFunc func(ctx context.Context, teamName string, excludeUserID string) ([]*domain.User, error)
	getActiveByTeamForReassignFunc func(ctx context.Context, teamName string, excludeUserIDs []string) ([]*domain.User, error)
}

func (m *mockUserRepository) CreateOrUpdate(ctx context.Context, user *domain.User) error {
	if m.createOrUpdateFunc != nil {
		return m.createOrUpdateFunc(ctx, user)
	}
	return nil
}

func (m *mockUserRepository) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserRepository) SetIsActive(ctx context.Context, userID string, isActive bool) error {
	if m.setIsActiveFunc != nil {
		return m.setIsActiveFunc(ctx, userID, isActive)
	}
	return nil
}

func (m *mockUserRepository) GetActiveByTeam(ctx context.Context, teamName string, excludeUserID string) ([]*domain.User, error) {
	if m.getActiveByTeamFunc != nil {
		return m.getActiveByTeamFunc(ctx, teamName, excludeUserID)
	}
	return nil, nil
}

func (m *mockUserRepository) GetActiveByTeamForReassign(ctx context.Context, teamName string, excludeUserIDs []string) ([]*domain.User, error) {
	if m.getActiveByTeamForReassignFunc != nil {
		return m.getActiveByTeamForReassignFunc(ctx, teamName, excludeUserIDs)
	}
	return nil, nil
}

func TestTeamHandler_AddTeam(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		existsFunc     func(ctx context.Context, teamName string) (bool, error)
		createFunc     func(ctx context.Context, team *domain.Team) error
		expectedStatus int
	}{
		{
			name: "success",
			requestBody: domain.Team{
				TeamName: "team1",
				Members: []domain.TeamMember{
					{UserID: "user1", Username: "user1", IsActive: true},
				},
			},
			existsFunc: func(ctx context.Context, teamName string) (bool, error) {
				return false, nil
			},
			createFunc: func(ctx context.Context, team *domain.Team) error {
				return nil
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "team exists error",
			requestBody: domain.Team{
				TeamName: "team1",
			},
			existsFunc: func(ctx context.Context, teamName string) (bool, error) {
				return true, nil
			},
			createFunc: nil,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid json",
			requestBody:    "invalid json",
			existsFunc:     nil,
			createFunc:     nil,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockTeamRepo := &mockTeamRepository{
				existsFunc: tt.existsFunc,
				createFunc: tt.createFunc,
			}
			mockUserRepo := &mockUserRepository{}
			teamUC := usecase.NewTeamUseCase(mockTeamRepo, mockUserRepo)
			handler := NewTeamHandler(teamUC)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.AddTeam(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestTeamHandler_GetTeam(t *testing.T) {
	tests := []struct {
		name           string
		teamName       string
		getByNameFunc  func(ctx context.Context, teamName string) (*domain.Team, error)
		expectedStatus int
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
			expectedStatus: http.StatusOK,
		},
		{
			name:     "not found",
			teamName: "team1",
			getByNameFunc: func(ctx context.Context, teamName string) (*domain.Team, error) {
				return nil, domain.ErrNotFound
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "missing team_name",
			teamName:       "",
			getByNameFunc:  nil,
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockTeamRepo := &mockTeamRepository{
				getByNameFunc: tt.getByNameFunc,
			}
			mockUserRepo := &mockUserRepository{}
			teamUC := usecase.NewTeamUseCase(mockTeamRepo, mockUserRepo)
			handler := NewTeamHandler(teamUC)

			req := httptest.NewRequest("GET", "/team/get?team_name="+tt.teamName, nil)
			w := httptest.NewRecorder()

			handler.GetTeam(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestNewTeamHandler(t *testing.T) {
	mockTeamRepo := &mockTeamRepository{}
	mockUserRepo := &mockUserRepository{}
	teamUC := usecase.NewTeamUseCase(mockTeamRepo, mockUserRepo)
	handler := NewTeamHandler(teamUC)
	if handler == nil {
		t.Error("Expected handler to be non-nil")
	}
}
