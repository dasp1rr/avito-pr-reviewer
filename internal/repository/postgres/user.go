package postgres

import (
	"context"
	"database/sql"
	"pr-service/internal/domain"

	"github.com/lib/pq"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateOrUpdate(ctx context.Context, user *domain.User) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (user_id, username, team_name, is_active) 
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id) 
		 DO UPDATE SET username = $2, team_name = $3, is_active = $4`,
		user.UserID, user.Username, user.TeamName, user.IsActive,
	)
	return err
}

func (r *userRepository) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	var user domain.User
	err := r.db.QueryRowContext(ctx,
		"SELECT user_id, username, team_name, is_active FROM users WHERE user_id = $1",
		userID,
	).Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) SetIsActive(ctx context.Context, userID string, isActive bool) error {
	result, err := r.db.ExecContext(ctx,
		"UPDATE users SET is_active = $1 WHERE user_id = $2",
		isActive, userID,
	)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userRepository) GetActiveByTeam(ctx context.Context, teamName string, excludeUserID string) ([]*domain.User, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT user_id, username, team_name, is_active FROM users WHERE team_name = $1 AND is_active = true AND user_id != $2 ORDER BY user_id",
		teamName, excludeUserID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}
	return users, rows.Err()
}

func (r *userRepository) GetActiveByTeamForReassign(ctx context.Context, teamName string, excludeUserIDs []string) ([]*domain.User, error) {
	query := "SELECT user_id, username, team_name, is_active FROM users WHERE team_name = $1 AND is_active = true"
	args := []interface{}{teamName}
	
	if len(excludeUserIDs) > 0 {
		query += " AND user_id != ALL($2::text[])"
		args = append(args, pq.Array(excludeUserIDs))
	}
	
	query += " ORDER BY user_id"
	
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}
	return users, rows.Err()
}

