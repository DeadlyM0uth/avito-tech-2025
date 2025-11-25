package models

import (
	"time"
)

// User представляет пользователя системы (внутренняя модель)
type User struct {
	ID        string    `json:"user_id" db:"id"`
	Name      string    `json:"username" db:"name"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	TeamID    string    `json:"team_id" db:"team_id"`
	TeamName  string    `json:"team_name" db:"-"`
	CreatedAt time.Time `json:"-" db:"created_at"`
	UpdatedAt time.Time `json:"-" db:"updated_at"`
}

// TeamMember представляет участника команды (для API)
type TeamMember struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

// Team представляет команду (для API)
type Team struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

// TeamInternal представляет команду (внутренняя модель)
type TeamInternal struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// PRStatus представляет статус Pull Request
type PRStatus string

const (
	PRStatusOpen   PRStatus = "OPEN"
	PRStatusMerged PRStatus = "MERGED"
)

// PullRequest представляет Pull Request (для API)
type PullRequest struct {
	PullRequestID     string   `json:"pull_request_id"`
	PullRequestName   string   `json:"pull_request_name"`
	AuthorID          string   `json:"author_id"`
	Status            PRStatus `json:"status"`
	AssignedReviewers []string `json:"assigned_reviewers"`
	CreatedAt         *string  `json:"createdAt,omitempty"`
	MergedAt          *string  `json:"mergedAt,omitempty"`
}

// PullRequestShort представляет краткую информацию о PR
type PullRequestShort struct {
	PullRequestID   string   `json:"pull_request_id"`
	PullRequestName string   `json:"pull_request_name"`
	AuthorID        string   `json:"author_id"`
	Status          PRStatus `json:"status"`
}

// PullRequestInternal представляет PR (внутренняя модель)
type PullRequestInternal struct {
	ID        string     `json:"id" db:"id"`
	Title     string     `json:"title" db:"title"`
	AuthorID  string     `json:"author_id" db:"author_id"`
	Status    PRStatus   `json:"status" db:"status"`
	Reviewers []string   `json:"reviewers" db:"-"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	MergedAt  *time.Time `json:"merged_at" db:"merged_at"`
}

// ErrorResponse представляет ответ с ошибкой
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail представляет детали ошибки
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
