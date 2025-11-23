package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"pr-service/internal/config"

	"github.com/gorilla/mux"
)

type Server struct {
	config      *config.Config
	deps        *Dependencies
	logger      *slog.Logger
	httpServer  *http.Server
	router      *mux.Router
}

func NewServer(cfg *config.Config, deps *Dependencies, logger *slog.Logger) *Server {
	router := mux.NewRouter()

	server := &Server{
		config: cfg,
		deps:   deps,
		logger: logger,
		router: router,
	}

	server.setupRoutes()

	return server
}

func (s *Server) setupRoutes() {
	s.logger.Info("Setting up routes")

	// Применяем middleware для логирования
	s.router.Use(loggingMiddleware(s.logger))

	// Teams
	s.router.HandleFunc("/team/add", s.deps.TeamHandler.AddTeam).Methods("POST")
	s.router.HandleFunc("/team/get", s.deps.TeamHandler.GetTeam).Methods("GET")

	// Users
	s.router.HandleFunc("/users/setIsActive", s.deps.UserHandler.SetIsActive).Methods("POST")
	s.router.HandleFunc("/users/getReview", s.deps.UserHandler.GetReview).Methods("GET")

	// Pull Requests
	s.router.HandleFunc("/pullRequest/create", s.deps.PullRequestHandler.CreatePR).Methods("POST")
	s.router.HandleFunc("/pullRequest/merge", s.deps.PullRequestHandler.MergePR).Methods("POST")
	s.router.HandleFunc("/pullRequest/reassign", s.deps.PullRequestHandler.ReassignReviewer).Methods("POST")

	// Health
	s.router.HandleFunc("/health", s.deps.HealthHandler.Health).Methods("GET")

	s.logger.Info("Routes configured successfully")
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%s", s.config.Port)
	
	s.httpServer = &http.Server{
		Addr:    addr,
		Handler: s.router,
	}

	s.logger.Info("Server starting", "address", addr)

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		s.logger.Error("Server failed to start", "error", err)
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down server")
	return s.httpServer.Shutdown(ctx)
}

