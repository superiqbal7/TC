package server

import (
	"context"
	"net/http"
	"time"

	"tradieconnect/backend/internal/common/response"
	"tradieconnect/backend/internal/platform/database"
)

func (s *Server) handleLiveness(w http.ResponseWriter, _ *http.Request) {
	data := map[string]interface{}{
		"status":         "ok",
		"service":        s.cfg.App.Name,
		"environment":    s.cfg.App.Environment,
		"uptime_seconds": int(time.Since(s.startedAt).Seconds()),
	}

	response.Success(w, http.StatusOK, "ok", data)
}

func (s *Server) handleReadiness(w http.ResponseWriter, _ *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := database.CheckHealth(ctx, s.db)
	if err != nil {
		response.Error(w, http.StatusServiceUnavailable, "service not ready", []response.ErrorItem{{
			Code:    "DATABASE_UNAVAILABLE",
			Message: err.Error(),
		}})
		return
	}

	response.Success(w, http.StatusOK, "ok", map[string]interface{}{
		"status":      "ready",
		"database":    "connected",
		"api_version": "v1",
	})
}
