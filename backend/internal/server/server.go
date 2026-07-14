package server

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"tradieconnect/backend/internal/config"
	"tradieconnect/backend/internal/middleware"
)

// Server wraps the HTTP server and foundation dependencies.
type Server struct {
	cfg       config.Config
	logger    *slog.Logger
	db        *sql.DB
	startedAt time.Time
	http      *http.Server
}

// New builds a server with route and middleware wiring.
func New(cfg config.Config, logger *slog.Logger, db *sql.DB) *Server {
	s := &Server{
		cfg:       cfg,
		logger:    logger,
		db:        db,
		startedAt: time.Now(),
	}

	router := s.newRouter()

	handler := middleware.Chain(
		router,
		middleware.RequestID(),
		middleware.Recovery(logger),
		middleware.SecurityHeaders(middleware.SecurityHeadersConfig{
			ContentSecurityPolicy: cfg.Security.ContentSecurityPolicy,
			XFrameOptions:         cfg.Security.XFrameOptions,
			XContentTypeOptions:   cfg.Security.XContentTypeOptions,
			ReferrerPolicy:        cfg.Security.ReferrerPolicy,
			XXSSProtection:        cfg.Security.XXSSProtection,
		}),
		middleware.CORS(cfg.CORS.AllowedOrigins),
		middleware.Logging(logger),
		middleware.RateLimit(middleware.RateLimitConfig{
			Enabled:      cfg.RateLimit.Enabled,
			Window:       cfg.RateLimit.Window,
			DefaultLimit: cfg.RateLimit.DefaultLimit,
			AuthLimit:    cfg.RateLimit.AuthLimit,
			WriteLimit:   cfg.RateLimit.WriteLimit,
			AdminLimit:   cfg.RateLimit.AdminLimit,
		}),
	)

	s.http = &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      handler,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	return s
}

// Start runs the HTTP server.
func (s *Server) Start() error {
	s.logger.Info("http_server_starting", "address", s.http.Addr)
	return s.http.ListenAndServe()
}

// Shutdown gracefully stops the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}
