package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/avito-tech/pr-reviewer/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TeamRepository предоставляет методы для работы с командами
type TeamRepository struct {
	db *pgxpool.Pool
}

// NewTeamRepository создает новый репозиторий команд
func NewTeamRepository(db *pgxpool.Pool) *TeamRepository {
	return &TeamRepository{db: db}
}

// CreateOrUpdate создает или обновляет команду
func (r *TeamRepository) CreateOrUpdate(ctx context.Context, teamName string) (string, error) {
	// Используем имя команды как ID
	teamID := teamName

	query := `
		INSERT INTO teams (id, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE
		SET name = EXCLUDED.name, updated_at = EXCLUDED.updated_at
		RETURNING id
	`

	now := time.Now()
	err := r.db.QueryRow(ctx, query, teamID, teamName, now, now).Scan(&teamID)
	if err != nil {
		return "", fmt.Errorf("failed to create or update team: %w", err)
	}

	return teamID, nil
}

// WithTx запускает функцию внутри транзакции, используя пул репозитория
func (r *TeamRepository) WithTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := fn(ctx, tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

// CreateOrUpdateTx то же, что CreateOrUpdate, но выполняется в переданной транзакции
func (r *TeamRepository) CreateOrUpdateTx(ctx context.Context, tx pgx.Tx, teamName string) (string, error) {
	teamID := teamName
	query := `
		INSERT INTO teams (id, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE
		SET name = EXCLUDED.name, updated_at = EXCLUDED.updated_at
		RETURNING id
	`

	now := time.Now()
	err := tx.QueryRow(ctx, query, teamID, teamName, now, now).Scan(&teamID)
	if err != nil {
		return "", fmt.Errorf("failed to create or update team: %w", err)
	}

	return teamID, nil
}

// GetByNameTx получает команду по имени используя переданную транзакцию
func (r *TeamRepository) GetByNameTx(ctx context.Context, tx pgx.Tx, name string) (*models.TeamInternal, error) {
	query := `
		SELECT id, name, created_at, updated_at
		FROM teams
		WHERE name = $1
	`

	var team models.TeamInternal
	err := tx.QueryRow(ctx, query, name).Scan(
		&team.ID, &team.Name, &team.CreatedAt, &team.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("team not found")
		}
		return nil, fmt.Errorf("failed to get team: %w", err)
	}

	return &team, nil
}

// GetByName получает команду по имени
func (r *TeamRepository) GetByName(ctx context.Context, name string) (*models.TeamInternal, error) {
	query := `
		SELECT id, name, created_at, updated_at
		FROM teams
		WHERE name = $1
	`

	var team models.TeamInternal
	err := r.db.QueryRow(ctx, query, name).Scan(
		&team.ID, &team.Name, &team.CreatedAt, &team.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("team not found")
		}
		return nil, fmt.Errorf("failed to get team: %w", err)
	}

	return &team, nil
}

// GetTeamWithMembers получает команду с участниками
func (r *TeamRepository) GetTeamWithMembers(ctx context.Context, teamName string) (*models.Team, error) {
	// Получаем команду
	teamInternal, err := r.GetByName(ctx, teamName)
	if err != nil {
		return nil, err
	}

	// Получаем участников
	users, err := r.getUsersByTeamID(ctx, teamInternal.ID)
	if err != nil {
		return nil, err
	}

	// Формируем ответ
	members := make([]models.TeamMember, 0, len(users))
	for _, user := range users {
		members = append(members, models.TeamMember{
			UserID:   user.ID,
			Username: user.Name,
			IsActive: user.IsActive,
		})
	}

	return &models.Team{
		TeamName: teamInternal.Name,
		Members:  members,
	}, nil
}

// getUsersByTeamID получает пользователей команды
func (r *TeamRepository) getUsersByTeamID(ctx context.Context, teamID string) ([]models.User, error) {
	query := `
		SELECT id, name, is_active, team_id, created_at, updated_at
		FROM users
		WHERE team_id = $1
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
