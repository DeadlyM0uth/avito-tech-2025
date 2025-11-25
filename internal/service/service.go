package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/avito-tech/pr-reviewer/internal/models"
	"github.com/avito-tech/pr-reviewer/internal/repository"
	"github.com/jackc/pgx/v5"
)

// Service предоставляет бизнес-логику приложения
type Service struct {
	teamRepo *repository.TeamRepository
	userRepo *repository.UserRepository
	prRepo   *repository.PRRepository
}

// NewService создает новый сервис
func NewService(teamRepo *repository.TeamRepository, userRepo *repository.UserRepository, prRepo *repository.PRRepository) *Service {
	return &Service{
		teamRepo: teamRepo,
		userRepo: userRepo,
		prRepo:   prRepo,
	}
}

// CreateTeam создает команду с участниками (создаёт/обновляет пользователей)
func (s *Service) CreateTeam(ctx context.Context, teamName string, members []models.TeamMember) (*models.Team, error) {
	// Выполняем всю операцию создания команды и её участников в транзакции
	err := s.teamRepo.WithTx(ctx, func(txCtx context.Context, tx pgx.Tx) error {

		// Создаем или обновляем команду
		teamID, err := s.teamRepo.CreateOrUpdateTx(txCtx, tx, teamName)
		if err != nil {
			return err
		}

		// Создаем или обновляем пользователей
		for _, member := range members {
			user := &models.User{
				ID:       member.UserID,
				Name:     member.Username,
				IsActive: member.IsActive,
			}
			if err := s.userRepo.CreateOrUpdateTx(txCtx, tx, user, teamID); err != nil {
				return fmt.Errorf("failed to create or update user %s: %w", member.UserID, err)
			}
		}

		return nil
	})

	if err != nil {
		if err.Error() == "TEAM_EXISTS" {
			return nil, fmt.Errorf("TEAM_EXISTS")
		}
		return nil, fmt.Errorf("failed to create team: %w", err)
	}

	// Получаем созданную команду с участниками (после успешной транзакции)
	team, err := s.teamRepo.GetTeamWithMembers(ctx, teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to get created team: %w", err)
	}

	return team, nil
}

// GetTeam получает команду по имени с участниками
func (s *Service) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	return s.teamRepo.GetTeamWithMembers(ctx, teamName)
}

// SetUserActive устанавливает флаг активности пользователя
func (s *Service) SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error) {
	_, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if err := s.userRepo.UpdateActive(ctx, userID, isActive); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Получаем обновленного пользователя
	updatedUser, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated user: %w", err)
	}

	return updatedUser, nil
}

// CreatePR создает новый PR и автоматически назначает ревьюеров
func (s *Service) CreatePR(ctx context.Context, prID, prName, authorID string) (*models.PullRequest, error) {
	// Проверяем, что автор существует
	author, err := s.userRepo.GetByID(ctx, authorID)
	if err != nil {
		return nil, fmt.Errorf("NOT_FOUND")
	}

	// Получаем активных пользователей команды автора (исключая самого автора)
	teamUsers, err := s.userRepo.GetActiveByTeamID(ctx, author.TeamID)
	if err != nil {
		return nil, fmt.Errorf("failed to get team users: %w", err)
	}

	// Фильтруем автора
	var candidates []models.User
	for _, user := range teamUsers {
		if user.ID != authorID {
			candidates = append(candidates, user)
		}
	}

	// Выбираем до 2 ревьюеров случайным образом
	reviewerIDs := s.selectRandomReviewers(candidates, 2)

	pr := &models.PullRequestInternal{
		ID:        prID,
		Title:     prName,
		AuthorID:  authorID,
		Status:    models.PRStatusOpen,
		Reviewers: reviewerIDs,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.prRepo.Create(ctx, pr); err != nil {
		if err.Error() == "PR_EXISTS" {
			return nil, fmt.Errorf("PR_EXISTS")
		}
		return nil, fmt.Errorf("failed to create PR: %w", err)
	}

	// Получаем созданный PR для ответа
	createdPR, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created PR: %w", err)
	}

	return s.convertToAPIPR(createdPR), nil
}

// MergePR переводит PR в статус MERGED (идемпотентная операция)
func (s *Service) MergePR(ctx context.Context, prID string) (*models.PullRequest, error) {
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("NOT_FOUND")
	}

	// Если уже в статусе MERGED, просто возвращаем текущее состояние
	if pr.Status == models.PRStatusMerged {
		return s.convertToAPIPR(pr), nil
	}

	// Обновляем статус
	if err := s.prRepo.UpdateStatus(ctx, prID, models.PRStatusMerged); err != nil {
		return nil, fmt.Errorf("failed to merge PR: %w", err)
	}

	// Получаем обновленный PR
	mergedPR, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get merged PR: %w", err)
	}

	return s.convertToAPIPR(mergedPR), nil
}

// ReassignReviewer переназначает ревьюера
func (s *Service) ReassignReviewer(ctx context.Context, prID, oldReviewerID string) (*models.PullRequest, string, error) {
	// Получаем PR
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, "", fmt.Errorf("NOT_FOUND")
	}

	// Получаем информацию о старом ревьюере
	oldReviewer, err := s.userRepo.GetByID(ctx, oldReviewerID)
	if err != nil {
		return nil, "", fmt.Errorf("NOT_FOUND")
	}

	// Получаем активных пользователей команды старого ревьюера (исключая старого ревьюера)
	teamUsers, err := s.userRepo.GetActiveByTeamID(ctx, oldReviewer.TeamID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get team users: %w", err)
	}

	// Фильтруем старого ревьюера и других текущих ревьюеров
	var candidates []models.User
	for _, user := range teamUsers {
		if user.ID != oldReviewerID {
			// Проверяем, что пользователь не является другим ревьюером этого PR
			isOtherReviewer := false
			for _, reviewerID := range pr.Reviewers {
				if reviewerID == user.ID {
					isOtherReviewer = true
					break
				}
			}
			if !isOtherReviewer {
				candidates = append(candidates, user)
			}
		}
	}

	if len(candidates) == 0 {
		return nil, "", fmt.Errorf("NO_CANDIDATE")
	}

	// Выбираем случайного ревьюера
	newReviewerID := candidates[rand.Intn(len(candidates))].ID

	// Заменяем ревьюера
	if err := s.prRepo.ReplaceReviewer(ctx, prID, oldReviewerID, newReviewerID); err != nil {
		if err.Error() == "PR_MERGED" {
			return nil, "", fmt.Errorf("PR_MERGED")
		}
		if err.Error() == "NOT_ASSIGNED" {
			return nil, "", fmt.Errorf("NOT_ASSIGNED")
		}
		return nil, "", fmt.Errorf("failed to replace reviewer: %w", err)
	}

	// Получаем обновленный PR
	updatedPR, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get updated PR: %w", err)
	}

	return s.convertToAPIPR(updatedPR), newReviewerID, nil
}

// GetPRsByReviewer получает список PR'ов, назначенных пользователю на ревью
func (s *Service) GetPRsByReviewer(ctx context.Context, userID string) ([]models.PullRequestShort, error) {
	_, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("NOT_FOUND")
	}

	return s.userRepo.GetPRsByReviewerID(ctx, userID)
}

// selectRandomReviewers выбирает случайных ревьюеров из списка кандидатов (до maxCount)
func (s *Service) selectRandomReviewers(candidates []models.User, maxCount int) []string {
	if len(candidates) == 0 {
		return []string{}
	}

	count := maxCount
	if len(candidates) < maxCount {
		count = len(candidates)
	}

	// Перемешиваем кандидатов
	shuffled := make([]models.User, len(candidates))
	copy(shuffled, candidates)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	// Выбираем первых count
	reviewers := make([]string, 0, count)
	for i := 0; i < count; i++ {
		reviewers = append(reviewers, shuffled[i].ID)
	}

	return reviewers
}

// convertToAPIPR конвертирует внутреннюю модель PR в API модель
func (s *Service) convertToAPIPR(pr *models.PullRequestInternal) *models.PullRequest {
	apiPR := &models.PullRequest{
		PullRequestID:     pr.ID,
		PullRequestName:   pr.Title,
		AuthorID:          pr.AuthorID,
		Status:            pr.Status,
		AssignedReviewers: pr.Reviewers,
	}

	// Форматируем даты
	if !pr.CreatedAt.IsZero() {
		createdAtStr := pr.CreatedAt.Format(time.RFC3339)
		apiPR.CreatedAt = &createdAtStr
	}
	if pr.MergedAt != nil && !pr.MergedAt.IsZero() {
		mergedAtStr := pr.MergedAt.Format(time.RFC3339)
		apiPR.MergedAt = &mergedAtStr
	}

	return apiPR
}
