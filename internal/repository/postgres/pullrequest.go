package postgres

import (
	"context"
	"database/sql"
	"pr-service/internal/domain"
	"time"

	"github.com/lib/pq"
)

type pullRequestRepository struct {
	db *sql.DB
}

func NewPullRequestRepository(db *sql.DB) domain.PullRequestRepository {
	return &pullRequestRepository{db: db}
}

func (r *pullRequestRepository) Create(ctx context.Context, pr *domain.PullRequest) error {
	now := time.Now()
	pr.CreatedAt = &now

	_, err := r.db.ExecContext(ctx,
		`INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status, assigned_reviewers, created_at) 
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		pr.PullRequestID, pr.PullRequestName, pr.AuthorID, pr.Status, pq.Array(pr.AssignedReviewers), pr.CreatedAt,
	)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return domain.ErrPRExists
		}
		return err
	}
	return nil
}

func (r *pullRequestRepository) GetByID(ctx context.Context, prID string) (*domain.PullRequest, error) {
	var pr domain.PullRequest
	var reviewers []string
	var createdAt, mergedAt sql.NullTime

	err := r.db.QueryRowContext(ctx,
		`SELECT pull_request_id, pull_request_name, author_id, status, assigned_reviewers, created_at, merged_at 
		 FROM pull_requests WHERE pull_request_id = $1`,
		prID,
	).Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, pq.Array(&reviewers), &createdAt, &mergedAt)

	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	pr.AssignedReviewers = reviewers
	if createdAt.Valid {
		pr.CreatedAt = &createdAt.Time
	}
	if mergedAt.Valid {
		pr.MergedAt = &mergedAt.Time
	}

	return &pr, nil
}

func (r *pullRequestRepository) Update(ctx context.Context, pr *domain.PullRequest) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE pull_requests 
		 SET status = $1, assigned_reviewers = $2, merged_at = $3 
		 WHERE pull_request_id = $4`,
		pr.Status, pq.Array(pr.AssignedReviewers), pr.MergedAt, pr.PullRequestID,
	)
	return err
}

func (r *pullRequestRepository) GetByReviewerID(ctx context.Context, reviewerID string) ([]*domain.PullRequestShort, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT DISTINCT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status 
		 FROM pull_requests pr, unnest(pr.assigned_reviewers) AS reviewer 
		 WHERE reviewer = $1 
		 ORDER BY pr.pull_request_id`,
		reviewerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []*domain.PullRequestShort
	for rows.Next() {
		var pr domain.PullRequestShort
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status); err != nil {
			return nil, err
		}
		prs = append(prs, &pr)
	}
	return prs, rows.Err()
}

func (r *pullRequestRepository) Exists(ctx context.Context, prID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM pull_requests WHERE pull_request_id = $1)",
		prID,
	).Scan(&exists)
	return exists, err
}
