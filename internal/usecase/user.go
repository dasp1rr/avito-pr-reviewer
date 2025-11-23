package usecase

import (
	"context"
	"pr-service/internal/domain"
)

type UserUseCase struct {
	userRepo domain.UserRepository
	prRepo   domain.PullRequestRepository
}

func NewUserUseCase(userRepo domain.UserRepository, prRepo domain.PullRequestRepository) *UserUseCase {
	return &UserUseCase{
		userRepo: userRepo,
		prRepo:   prRepo,
	}
}

func (uc *UserUseCase) SetIsActive(ctx context.Context, userID string, isActive bool) (*domain.User, error) {
	err := uc.userRepo.SetIsActive(ctx, userID, isActive)
	if err != nil {
		return nil, err
	}
	return uc.userRepo.GetByID(ctx, userID)
}

func (uc *UserUseCase) GetReviews(ctx context.Context, userID string) ([]*domain.PullRequestShort, error) {
	_, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return uc.prRepo.GetByReviewerID(ctx, userID)
}

