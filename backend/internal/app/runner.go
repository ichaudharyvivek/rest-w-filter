package app

import (
	"context"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/config"
	pg "github.com/ichaudharyvivek/rest-w-filter/backend/internal/repository/postgres"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/service"
	httpS "github.com/ichaudharyvivek/rest-w-filter/backend/internal/transport/http"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/transport/http/handler"
	"slices"
	"strings"

	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"

	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

func build(cfg *config.Config, db *gorm.DB) []Runner {
	assetsDB := pg.NewAssetRepository(db)
	assetsService := service.NewAssetService(assetsDB)

	return []Runner{
		httpS.NewServer(cfg.Server,
			handler.NewHealthHandler(),
			handler.NewAssetHandler(assetsService),
		),
	}
}

func getRunners(cfg *config.Config, db *gorm.DB, want []string) ([]Runner, error) {
	all := build(cfg, db)
	if slices.Contains(want, "all") {
		return all, nil
	}

	matches := func(name, selector string) bool {
		return name == selector || strings.HasPrefix(name, selector+".")
	}

	for _, selector := range want {
		if !slices.ContainsFunc(all, func(r Runner) bool { return matches(r.Name(), selector) }) {
			return nil, errorsx.Newf("unknown component %q", selector)
		}
	}

	var selected []Runner
	for _, r := range all {
		if slices.ContainsFunc(want, func(selector string) bool { return matches(r.Name(), selector) }) {
			selected = append(selected, r)
		}
	}
	return selected, nil
}

func start(ctx context.Context, runners []Runner) error {
	g, ctx := errgroup.WithContext(ctx)
	for _, r := range runners {
		g.Go(func() error {
			if err := r.Run(ctx); err != nil {
				return errorsx.Wrap(err, "failed to start "+r.Name())
			}
			return nil
		})
	}
	return g.Wait()
}
