package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/avito-tech/pr-reviewer/internal/logger"
	"github.com/avito-tech/pr-reviewer/internal/models"
	"github.com/avito-tech/pr-reviewer/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Handler предоставляет HTTP handlers
type Handler struct {
	service *service.Service
}

// NewHandler создает новый handler
func NewHandler(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

// SetupRoutes настраивает маршруты согласно OpenAPI спецификации
func (h *Handler) SetupRoutes(log *logger.Logger) *chi.Mux {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(logger.SlogLogger(log))
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Health check
	r.Get("/health", h.HealthCheck)

	// API routes согласно спецификации
	r.Post("/team/add", h.CreateTeam)
	r.Get("/team/get", h.GetTeam)
	r.Post("/users/setIsActive", h.SetUserActive)
	r.Post("/pullRequest/create", h.CreatePR)
	r.Post("/pullRequest/merge", h.MergePR)
	r.Post("/pullRequest/reassign", h.ReassignReviewer)
	r.Get("/users/getReview", h.GetPRsByReviewer)

	return r
}

// HealthCheck проверяет состояние сервиса
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// CreateTeam создает команду с участниками
func (h *Handler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	var req models.Team

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "invalid request body")
		return
	}

	if req.TeamName == "" {
		respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "team_name is required")
		return
	}

	team, err := h.service.CreateTeam(r.Context(), req.TeamName, req.Members)
	if err != nil {
		if err.Error() == "TEAM_EXISTS" {
			respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "team_name already exists")
			return
		}
		respondError(w, http.StatusInternalServerError, "NOT_FOUND", err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{"team": team})
}

// GetTeam получает команду по имени
func (h *Handler) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		respondError(w, http.StatusBadRequest, "NOT_FOUND", "team_name parameter is required")
		return
	}

	team, err := h.service.GetTeam(r.Context(), teamName)
	if err != nil {
		respondError(w, http.StatusNotFound, "NOT_FOUND", "team not found")
		return
	}

	respondJSON(w, http.StatusOK, team)
}

// SetUserActive устанавливает флаг активности пользователя
func (h *Handler) SetUserActive(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID   string `json:"user_id"`
		IsActive bool   `json:"is_active"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "NOT_FOUND", "invalid request body")
		return
	}

	if req.UserID == "" {
		respondError(w, http.StatusBadRequest, "NOT_FOUND", "user_id is required")
		return
	}

	user, err := h.service.SetUserActive(r.Context(), req.UserID, req.IsActive)
	if err != nil {
		if err.Error() == "user not found" {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "user not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "NOT_FOUND", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{"user": user})
}

// CreatePR создает новый PR
func (h *Handler) CreatePR(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID   string `json:"pull_request_id"`
		PullRequestName string `json:"pull_request_name"`
		AuthorID        string `json:"author_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "PR_EXISTS", "invalid request body")
		return
	}

	if req.PullRequestID == "" || req.PullRequestName == "" || req.AuthorID == "" {
		respondError(w, http.StatusBadRequest, "PR_EXISTS", "pull_request_id, pull_request_name and author_id are required")
		return
	}

	pr, err := h.service.CreatePR(r.Context(), req.PullRequestID, req.PullRequestName, req.AuthorID)
	if err != nil {
		if err.Error() == "PR_EXISTS" {
			respondError(w, http.StatusConflict, "PR_EXISTS", "PR id already exists")
			return
		}
		if err.Error() == "NOT_FOUND" {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "author or team not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "NOT_FOUND", err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{"pr": pr})
}

// MergePR переводит PR в статус MERGED
func (h *Handler) MergePR(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID string `json:"pull_request_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "NOT_FOUND", "invalid request body")
		return
	}

	if req.PullRequestID == "" {
		respondError(w, http.StatusBadRequest, "NOT_FOUND", "pull_request_id is required")
		return
	}

	pr, err := h.service.MergePR(r.Context(), req.PullRequestID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "PR not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "NOT_FOUND", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{"pr": pr})
}

// ReassignReviewer переназначает ревьюера
func (h *Handler) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID string `json:"pull_request_id"`
		OldUserID     string `json:"old_user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "NOT_ASSIGNED", "invalid request body")
		return
	}

	if req.PullRequestID == "" || req.OldUserID == "" {
		respondError(w, http.StatusBadRequest, "NOT_ASSIGNED", "pull_request_id and old_user_id are required")
		return
	}

	pr, newReviewerID, err := h.service.ReassignReviewer(r.Context(), req.PullRequestID, req.OldUserID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "PR or user not found")
			return
		}
		if err.Error() == "PR_MERGED" {
			respondError(w, http.StatusConflict, "PR_MERGED", "cannot reassign on merged PR")
			return
		}
		if err.Error() == "NOT_ASSIGNED" {
			respondError(w, http.StatusConflict, "NOT_ASSIGNED", "reviewer is not assigned to this PR")
			return
		}
		if err.Error() == "NO_CANDIDATE" {
			respondError(w, http.StatusConflict, "NO_CANDIDATE", "no active replacement candidate in team")
			return
		}
		respondError(w, http.StatusInternalServerError, "NOT_FOUND", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"pr":          pr,
		"replaced_by": newReviewerID,
	})
}

// GetPRsByReviewer получает список PR'ов, назначенных пользователю на ревью
func (h *Handler) GetPRsByReviewer(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "NOT_FOUND", "user_id parameter is required")
		return
	}

	prs, err := h.service.GetPRsByReviewer(r.Context(), userID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "user not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "NOT_FOUND", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":       userID,
		"pull_requests": prs,
	})
}

// respondJSON отправляет JSON ответ
func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// respondError отправляет ошибку в формате JSON согласно спецификации
func respondError(w http.ResponseWriter, status int, code, message string) {
	respondJSON(w, status, models.ErrorResponse{
		Error: models.ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}
