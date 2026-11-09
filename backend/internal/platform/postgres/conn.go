package database

import (
	"context"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/config"
	"time"

	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	maxOpenConns    = 25
	maxIdleConns    = 25
	connMaxLifetime = 15 * time.Minute
	connMaxIdleTime = 5 * time.Minute
)

func New(ctx context.Context, cfg config.Database) (*gorm.DB, error) {
	dsn := cfg.DSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt:            true,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, errorsx.Wrap(err, "failed to open postgres database")
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, errorsx.Wrap(err, "failed to get sql.DB")
	}
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetConnMaxLifetime(connMaxLifetime)
	sqlDB.SetConnMaxIdleTime(connMaxIdleTime)

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(pingCtx); err != nil {
		return nil, errorsx.Wrap(err, "failed to establish database connection")
	}

	return db, nil
}
