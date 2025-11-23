package usecase

import (
	"context"
	"pr-service/internal/domain"
)

type TeamUseCase struct {
	teamRepo domain.TeamRepository
	userRepo domain.UserRepository
}

func NewTeamUseCase(teamRepo domain.TeamRepository, userRepo domain.UserRepository) *TeamUseCase {
	return &TeamUseCase{
		teamRepo: teamRepo,
		userRepo: userRepo,
	}
}

func (uc *TeamUseCase) CreateTeam(ctx context.Context, team *domain.Team) error {
	exists, err := uc.teamRepo.Exists(ctx, team.TeamName)
	if err != nil {
		return err
	}
	if exists {
		return domain.ErrTeamExists
	}

	return uc.teamRepo.Create(ctx, team)
}

func (uc *TeamUseCase) GetTeam(ctx context.Context, teamName string) (*domain.Team, error) {
	return uc.teamRepo.GetByName(ctx, teamName)
}

