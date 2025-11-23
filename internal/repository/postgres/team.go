package postgres

import (
	"context"
	"database/sql"
	"pr-service/internal/domain"

	"github.com/lib/pq"
)

type teamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) domain.TeamRepository {
	return &teamRepository{db: db}
}

func (r *teamRepository) Create(ctx context.Context, team *domain.Team) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		"INSERT INTO teams (team_name) VALUES ($1)",
		team.TeamName,
	)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return domain.ErrTeamExists
		}
		return err
	}

	for _, member := range team.Members {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO users (user_id, username, team_name, is_active) 
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (user_id) 
			 DO UPDATE SET username = $2, team_name = $3, is_active = $4`,
			member.UserID, member.Username, team.TeamName, member.IsActive,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *teamRepository) GetByName(ctx context.Context, teamName string) (*domain.Team, error) {
	var team domain.Team
	team.TeamName = teamName

	rows, err := r.db.QueryContext(ctx,
		"SELECT user_id, username, is_active FROM users WHERE team_name = $1 ORDER BY user_id",
		teamName,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var member domain.TeamMember
		if err := rows.Scan(&member.UserID, &member.Username, &member.IsActive); err != nil {
			return nil, err
		}
		team.Members = append(team.Members, member)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if len(team.Members) == 0 {
		var exists bool
		err = r.db.QueryRowContext(ctx,
			"SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)",
			teamName,
		).Scan(&exists)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, domain.ErrNotFound
		}
	}

	return &team, nil
}

func (r *teamRepository) Exists(ctx context.Context, teamName string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)",
		teamName,
	).Scan(&exists)
	return exists, err
}

