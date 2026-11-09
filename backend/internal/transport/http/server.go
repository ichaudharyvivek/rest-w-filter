package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/config"

	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
)

type Server struct {
	server *http.Server
}

func NewServer(cfg config.Server, registrars ...RouteRegistrar) *Server {
	return &Server{
		server: &http.Server{
			Addr:              fmt.Sprintf(":%s", cfg.Port),
			Handler:           newRouter(registrars...),
			ReadHeaderTimeout: cfg.ReadTimeout,
			ReadTimeout:       cfg.ReadTimeout,
			WriteTimeout:      cfg.WriteTimeout,
			IdleTimeout:       cfg.IdleTimeout,
		},
	}
}

func (s *Server) Name() string {
	return "api"
}

func (s *Server) Run(ctx context.Context) error {
	stop := context.AfterFunc(ctx, func() { _ = s.server.Close() })
	defer stop()

	if err := s.server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return errorsx.Wrap(err, "serve http")
	}
	return nil
}
