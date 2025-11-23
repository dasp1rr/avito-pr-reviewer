package domain

import "context"

type TeamRepository interface {
	Create(ctx context.Context, team *Team) error
	GetByName(ctx context.Context, teamName string) (*Team, error)
	Exists(ctx context.Context, teamName string) (bool, error)
}

type UserRepository interface {
	CreateOrUpdate(ctx context.Context, user *User) error
	GetByID(ctx context.Context, userID string) (*User, error)
	SetIsActive(ctx context.Context, userID string, isActive bool) error
	GetActiveByTeam(ctx context.Context, teamName string, excludeUserID string) ([]*User, error)
	GetActiveByTeamForReassign(ctx context.Context, teamName string, excludeUserIDs []string) ([]*User, error)
}

type PullRequestRepository interface {
	Create(ctx context.Context, pr *PullRequest) error
	GetByID(ctx context.Context, prID string) (*PullRequest, error)
	Update(ctx context.Context, pr *PullRequest) error
	GetByReviewerID(ctx context.Context, reviewerID string) ([]*PullRequestShort, error)
	Exists(ctx context.Context, prID string) (bool, error)
}
