package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/avito-tech/pr-reviewer/internal/models"
)

// PRRepository предоставляет методы для работы с Pull Request'ами
type PRRepository struct {
	db *pgxpool.Pool
}

// NewPRRepository создает новый репозиторий PR
func NewPRRepository(db *pgxpool.Pool) *PRRepository {
	return &PRRepository{db: db}
}

// Create создает новый PR
func (r *PRRepository) Create(ctx context.Context, pr *models.PullRequestInternal) error {
	// Проверяем, что PR с таким ID не существует
	existing, err := r.GetByID(ctx, pr.ID)
	if err == nil && existing != nil {
		return fmt.Errorf("PR_EXISTS")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Создаем PR
	query := `
		INSERT INTO pull_requests (id, title, author_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	
	_, err = tx.Exec(ctx, query, pr.ID, pr.Title, pr.AuthorID, pr.Status, pr.CreatedAt, pr.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create PR: %w", err)
	}

	// Добавляем ревьюеров
	for _, reviewerID := range pr.Reviewers {
		reviewerQuery := `
			INSERT INTO pr_reviewers (pr_id, reviewer_id, created_at)
			VALUES ($1, $2, NOW())
		`
		_, err = tx.Exec(ctx, reviewerQuery, pr.ID, reviewerID)
		if err != nil {
			return fmt.Errorf("failed to add reviewer: %w", err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetByID получает PR по ID
func (r *PRRepository) GetByID(ctx context.Context, id string) (*models.PullRequestInternal, error) {
	query := `
		SELECT id, title, author_id, status, created_at, updated_at, merged_at
		FROM pull_requests
		WHERE id = $1
	`
	
	var pr models.PullRequestInternal
	err := r.db.QueryRow(ctx, query, id).Scan(
		&pr.ID, &pr.Title, &pr.AuthorID, &pr.Status, &pr.CreatedAt, &pr.UpdatedAt, &pr.MergedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("PR not found")
		}
		return nil, fmt.Errorf("failed to get PR: %w", err)
	}

	// Получаем ревьюеров
	reviewers, err := r.getReviewersByPRID(ctx, id)
	if err != nil {
		return nil, err
	}
	pr.Reviewers = reviewers

	return &pr, nil
}

// UpdateStatus обновляет статус PR и устанавливает merged_at при необходимости
func (r *PRRepository) UpdateStatus(ctx context.Context, id string, status models.PRStatus) error {
	var query string
	if status == models.PRStatusMerged {
		query = `
			UPDATE pull_requests
			SET status = $1, updated_at = NOW(), merged_at = COALESCE(merged_at, NOW())
			WHERE id = $2
		`
	} else {
		query = `
			UPDATE pull_requests
			SET status = $1, updated_at = NOW()
			WHERE id = $2
		`
	}
	
	result, err := r.db.Exec(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update PR status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("PR not found")
	}

	return nil
}

// ReplaceReviewer заменяет одного ревьюера на другого
func (r *PRRepository) ReplaceReviewer(ctx context.Context, prID, oldReviewerID, newReviewerID string) error {
	// Проверяем, что PR не в статусе MERGED
	pr, err := r.GetByID(ctx, prID)
	if err != nil {
		return err
	}
	if pr.Status == models.PRStatusMerged {
		return fmt.Errorf("PR_MERGED")
	}

	// Проверяем, что старый ревьюер назначен
	found := false
	for _, reviewerID := range pr.Reviewers {
		if reviewerID == oldReviewerID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("NOT_ASSIGNED")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Удаляем старого ревьюера
	deleteQuery := `
		DELETE FROM pr_reviewers
		WHERE pr_id = $1 AND reviewer_id = $2
	`
	_, err = tx.Exec(ctx, deleteQuery, prID, oldReviewerID)
	if err != nil {
		return fmt.Errorf("failed to remove old reviewer: %w", err)
	}

	// Добавляем нового ревьюера
	insertQuery := `
		INSERT INTO pr_reviewers (pr_id, reviewer_id, created_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (pr_id, reviewer_id) DO NOTHING
	`
	_, err = tx.Exec(ctx, insertQuery, prID, newReviewerID)
	if err != nil {
		return fmt.Errorf("failed to add new reviewer: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// getReviewersByPRID получает список ID ревьюеров для PR
func (r *PRRepository) getReviewersByPRID(ctx context.Context, prID string) ([]string, error) {
	query := `
		SELECT reviewer_id
		FROM pr_reviewers
		WHERE pr_id = $1
		ORDER BY created_at
	`
	
	rows, err := r.db.Query(ctx, query, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get reviewers: %w", err)
	}
	defer rows.Close()
	
	var reviewers []string
	for rows.Next() {
		var reviewerID string
		if err := rows.Scan(&reviewerID); err != nil {
			return nil, fmt.Errorf("failed to scan reviewer ID: %w", err)
		}
		reviewers = append(reviewers, reviewerID)
	}
	
	return reviewers, rows.Err()
}
