package handler

import (
	"net/http"

	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/httpx"
	obs "github.com/ichaudharyvivek/rest-w-filter/backend/pkg/observability"

	"github.com/go-chi/chi/v5"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) RegisterRoutes(r chi.Router) {
	r.Get("/health", httpx.Handle(h.getHealth))
}

func (h *HealthHandler) getHealth(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	tag := "HealthHandler.GetHealth"
	obs.Log(ctx).Info().Str("tag", tag).Msg("health check request")
	return httpx.JSON(w, http.StatusOK, map[string]string{
		"message": "all services are running",
	})
}
