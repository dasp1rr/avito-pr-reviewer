package app

import (
	"context"
	"database/sql"
	"log/slog"
	"pr-service/internal/config"
	"pr-service/internal/database"
	"pr-service/internal/handler"
	"pr-service/internal/logger"
	"pr-service/internal/repository/postgres"
	"pr-service/internal/usecase"
)

type App struct {
	config *config.Config
	logger *slog.Logger
	db     *sql.DB
	server *Server
}

func New(cfg *config.Config) (*App, error) {
	log := logger.New()
	slog.SetDefault(log)

	log.Info("Initializing application", "port", cfg.Port)

	// Подключение к БД
	db, err := database.Connect(cfg, log)
	if err != nil {
		log.Error("Failed to connect to database", "error", err)
		return nil, err
	}
	log.Info("Database connected successfully")

	// Применение миграций
	if err := database.RunMigrations(db, "internal/database/migrations", log); err != nil {
		log.Error("Failed to run migrations", "error", err)
		db.Close()
		return nil, err
	}
	log.Info("Migrations applied successfully")

	// Инициализация зависимостей
	deps := initDependencies(db, log)

	// Создание HTTP сервера
	server := NewServer(cfg, deps, log)

	return &App{
		config: cfg,
		logger: log,
		db:     db,
		server: server,
	}, nil
}

func (a *App) Run() error {
	defer a.db.Close()

	a.logger.Info("Starting server", "port", a.config.Port)
	return a.server.Start()
}

func (a *App) Shutdown(ctx context.Context) error {
	a.logger.Info("Shutting down application")
	return a.server.Shutdown(ctx)
}

type Dependencies struct {
	TeamHandler        *handler.TeamHandler
	UserHandler        *handler.UserHandler
	PullRequestHandler *handler.PullRequestHandler
	HealthHandler      *handler.HealthHandler
}

func initDependencies(db *sql.DB, logger *slog.Logger) *Dependencies {
	logger.Info("Initializing dependencies")

	// Репозитории
	teamRepo := postgres.NewTeamRepository(db)
	userRepo := postgres.NewUserRepository(db)
	prRepo := postgres.NewPullRequestRepository(db)

	logger.Debug("Repositories initialized")

	// Use cases
	teamUC := usecase.NewTeamUseCase(teamRepo, userRepo)
	userUC := usecase.NewUserUseCase(userRepo, prRepo)
	prUC := usecase.NewPullRequestUseCase(prRepo, userRepo, teamRepo)

	logger.Debug("Use cases initialized")

	// Handlers
	teamHandler := handler.NewTeamHandler(teamUC)
	userHandler := handler.NewUserHandler(userUC)
	prHandler := handler.NewPullRequestHandler(prUC)
	healthHandler := handler.NewHealthHandler()

	logger.Debug("Handlers initialized")

	return &Dependencies{
		TeamHandler:        teamHandler,
		UserHandler:        userHandler,
		PullRequestHandler: prHandler,
		HealthHandler:      healthHandler,
	}
}
