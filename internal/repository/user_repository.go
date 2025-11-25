package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/avito-tech/pr-reviewer/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserRepository предоставляет методы для работы с пользователями
type UserRepository struct {
	db *pgxpool.Pool
}

// NewUserRepository создает новый репозиторий пользователей
func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

// CreateOrUpdate создает или обновляет пользователя
func (r *UserRepository) CreateOrUpdate(ctx context.Context, user *models.User, teamID string) error {
	query := `
		INSERT INTO users (id, name, is_active, team_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE
		SET name = EXCLUDED.name, 
		    is_active = EXCLUDED.is_active,
		    team_id = EXCLUDED.team_id,
		    updated_at = EXCLUDED.updated_at
	`

	now := time.Now()
	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}
	user.UpdatedAt = now
	user.TeamID = teamID

	_, err := r.db.Exec(ctx, query, user.ID, user.Name, user.IsActive, teamID, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create or update user: %w", err)
	}

	return nil
}

// CreateOrUpdateTx тот же, что CreateOrUpdate, но использует переданную транзакцию
func (r *UserRepository) CreateOrUpdateTx(ctx context.Context, tx pgx.Tx, user *models.User, teamID string) error {
	query := `
		INSERT INTO users (id, name, is_active, team_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE
		SET name = EXCLUDED.name, 
			is_active = EXCLUDED.is_active,
			team_id = EXCLUDED.team_id,
			updated_at = EXCLUDED.updated_at
	`

	now := time.Now()
	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}
	user.UpdatedAt = now
	user.TeamID = teamID

	_, err := tx.Exec(ctx, query, user.ID, user.Name, user.IsActive, teamID, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create or update user: %w", err)
	}

	return nil
}

// GetByID получает пользователя по ID
func (r *UserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	query := `
		SELECT u.id, u.name, u.is_active, u.team_id, u.created_at, u.updated_at, t.name
		FROM users u
		INNER JOIN teams t ON u.team_id = t.id
		WHERE u.id = $1
	`

	var user models.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Name, &user.IsActive, &user.TeamID, &user.CreatedAt, &user.UpdatedAt, &user.TeamName,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

// GetActiveByTeamID получает активных пользователей команды
func (r *UserRepository) GetActiveByTeamID(ctx context.Context, teamID string) ([]models.User, error) {
	query := `
		SELECT id, name, is_active, team_id, created_at, updated_at
		FROM users
		WHERE team_id = $1 AND is_active = true
		ORDER BY name
	`

	rows, err := r.db.Query(ctx, query, teamID)
	if err != nil {
		return nil, fmt.Errorf("failed to get users by team: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.IsActive, &user.TeamID, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}

	return users, rows.Err()
}

// UpdateActive обновляет статус активности пользователя
func (r *UserRepository) UpdateActive(ctx context.Context, id string, isActive bool) error {
	query := `
		UPDATE users
		SET is_active = $1, updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.Exec(ctx, query, isActive, id)
	if err != nil {
		return fmt.Errorf("failed to update user active status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

// GetPRsByReviewerID получает PR'ы, назначенные пользователю на ревью
func (r *UserRepository) GetPRsByReviewerID(ctx context.Context, reviewerID string) ([]models.PullRequestShort, error) {
	query := `
		SELECT pr.id, pr.title, pr.author_id, pr.status
		FROM pull_requests pr
		INNER JOIN pr_reviewers prr ON pr.id = prr.pr_id
		WHERE prr.reviewer_id = $1
		ORDER BY pr.created_at DESC
	`

	rows, err := r.db.Query(ctx, query, reviewerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PRs by reviewer: %w", err)
	}
	defer rows.Close()

	var prs []models.PullRequestShort
	for rows.Next() {
		var pr models.PullRequestShort
		var status string
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &status); err != nil {
			return nil, fmt.Errorf("failed to scan PR: %w", err)
		}
		pr.Status = models.PRStatus(status)
		prs = append(prs, pr)
	}

	return prs, rows.Err()
}
