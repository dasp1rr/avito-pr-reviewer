package usecase

import (
	"context"
	"math/rand"
	"pr-service/internal/domain"
	"time"
)

type PullRequestUseCase struct {
	prRepo   domain.PullRequestRepository
	userRepo domain.UserRepository
	teamRepo domain.TeamRepository
}

func NewPullRequestUseCase(prRepo domain.PullRequestRepository, userRepo domain.UserRepository, teamRepo domain.TeamRepository) *PullRequestUseCase {
	return &PullRequestUseCase{
		prRepo:   prRepo,
		userRepo: userRepo,
		teamRepo: teamRepo,
	}
}

func (uc *PullRequestUseCase) CreatePR(ctx context.Context, prID, prName, authorID string) (*domain.PullRequest, error) {
	exists, err := uc.prRepo.Exists(ctx, prID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrPRExists
	}

	author, err := uc.userRepo.GetByID(ctx, authorID)
	if err != nil {
		return nil, err
	}

	candidates, err := uc.userRepo.GetActiveByTeam(ctx, author.TeamName, authorID)
	if err != nil {
		return nil, err
	}

	reviewers := uc.selectReviewers(candidates, 2)

	pr := &domain.PullRequest{
		PullRequestID:     prID,
		PullRequestName:   prName,
		AuthorID:          authorID,
		Status:            domain.PRStatusOpen,
		AssignedReviewers: reviewers,
	}

	err = uc.prRepo.Create(ctx, pr)
	if err != nil {
		return nil, err
	}

	return pr, nil
}

func (uc *PullRequestUseCase) MergePR(ctx context.Context, prID string) (*domain.PullRequest, error) {
	pr, err := uc.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, err
	}

	if pr.Status == domain.PRStatusMerged {
		return pr, nil
	}

	now := time.Now()
	pr.Status = domain.PRStatusMerged
	pr.MergedAt = &now

	err = uc.prRepo.Update(ctx, pr)
	if err != nil {
		return nil, err
	}

	return pr, nil
}

func (uc *PullRequestUseCase) ReassignReviewer(ctx context.Context, prID, oldUserID string) (*domain.PullRequest, string, error) {
	pr, err := uc.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, "", err
	}

	if pr.Status == domain.PRStatusMerged {
		return nil, "", domain.ErrPRMerged
	}

	found := false
	for _, reviewerID := range pr.AssignedReviewers {
		if reviewerID == oldUserID {
			found = true
			break
		}
	}
	if !found {
		return nil, "", domain.ErrNotAssigned
	}

	oldUser, err := uc.userRepo.GetByID(ctx, oldUserID)
	if err != nil {
		return nil, "", err
	}

	excludeIDs := append(pr.AssignedReviewers, pr.AuthorID)
	candidates, err := uc.userRepo.GetActiveByTeamForReassign(ctx, oldUser.TeamName, excludeIDs)
	if err != nil {
		return nil, "", err
	}

	if len(candidates) == 0 {
		return nil, "", domain.ErrNoCandidate
	}

	newReviewer := uc.selectReviewers(candidates, 1)
	if len(newReviewer) == 0 {
		return nil, "", domain.ErrNoCandidate
	}

	for i, reviewerID := range pr.AssignedReviewers {
		if reviewerID == oldUserID {
			pr.AssignedReviewers[i] = newReviewer[0]
			break
		}
	}

	err = uc.prRepo.Update(ctx, pr)
	if err != nil {
		return nil, "", err
	}

	return pr, newReviewer[0], nil
}

func (uc *PullRequestUseCase) selectReviewers(candidates []*domain.User, maxCount int) []string {
	if len(candidates) == 0 {
		return []string{}
	}

	count := maxCount
	if len(candidates) < count {
		count = len(candidates)
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	shuffled := make([]*domain.User, len(candidates))
	copy(shuffled, candidates)
	rng.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	reviewers := make([]string, 0, count)
	for i := 0; i < count; i++ {
		reviewers = append(reviewers, shuffled[i].UserID)
	}

	return reviewers
}

