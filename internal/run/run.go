package run

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/avito-tech/pr-reviewer/internal/config"
	"github.com/avito-tech/pr-reviewer/internal/database"
	"github.com/avito-tech/pr-reviewer/internal/handler"
	"github.com/avito-tech/pr-reviewer/internal/logger"
	"github.com/avito-tech/pr-reviewer/internal/repository"
	"github.com/avito-tech/pr-reviewer/internal/service"
)

// Run запускает приложение
func Run(w io.Writer) error {
	// Настройка логирования
	logger := logger.NewLogger(w)

	// Загрузка конфигурации
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	ctx := context.Background()

	// Инициализация базы данных
	db, err := database.NewDB(ctx, &cfg.Database)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	logger.Info("Database connection established")

	// Инициализация репозиториев
	teamRepo := repository.NewTeamRepository(db.Pool)
	userRepo := repository.NewUserRepository(db.Pool)
	prRepo := repository.NewPRRepository(db.Pool)

	// Инициализация сервиса
	svc := service.NewService(teamRepo, userRepo, prRepo)

	// Инициализация handlers
	h := handler.NewHandler(svc)
	router := h.SetupRoutes(logger)

	// Настройка HTTP сервера
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	// Graceful shutdown
	go func() {
		slog.Info("Server starting", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Ожидание сигнала для graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}

	logger.Info("Server exited")
	return nil
}
