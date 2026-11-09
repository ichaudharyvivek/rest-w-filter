package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/config"
	"github.com/ichaudharyvivek/rest-w-filter/backend/migrations"

	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
)

const (
	dialect       = "pgx"
	migrationsDir = "migrations"
)

var (
	flags = flag.NewFlagSet("migrate", flag.ContinueOnError)
	dir   = flags.String("dir", ".", "path to the migrations root within the embedded FS")
)

func run(ctx context.Context, argv []string) error {
	flags.Usage = usage
	if err := flags.Parse(argv); err != nil {
		if errorsx.Is(err, flag.ErrHelp) {
			return nil // -h: usage already printed; not a failure
		}
		return errorsx.Wrap(err, "parse args")
	}

	args := flags.Args()
	if len(args) == 0 {
		return errorsx.New("no command provided; see 'migrate -h'")
	}

	command, cmdArgs := args[0], args[1:]
	switch command {
	case "create":
		return create(cmdArgs)
	case "fix":
		return goose.Fix(migrationsDir)
	default:
		return migrate(ctx, command, cmdArgs)
	}
}

func openDB() (*sql.DB, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, errorsx.Wrap(err, "error in loading config")
	}

	db, err := goose.OpenDBWithDriver(dialect, cfg.Database.DSN())
	if err != nil {
		return nil, errorsx.Wrap(err, "open db")
	}
	return db, nil
}

func migrate(ctx context.Context, command string, args []string) error {
	db, err := openDB()
	if err != nil {
		return err
	}
	defer func() {
		if cerr := db.Close(); cerr != nil {
			log.Printf("close db: %v", cerr)
		}
	}()

	goose.SetBaseFS(migrations.FS)
	if err = goose.RunContext(ctx, command, db, *dir, args...); err != nil {
		return errorsx.Wrap(err, "run "+command)
	}
	return nil
}

func create(args []string) error {
	if len(args) == 0 {
		return errorsx.New("create requires a NAME, e.g. migrate create add_users_table")
	}
	name := args[0]
	migrationType := "sql"
	if len(args) > 1 {
		migrationType = args[1]
	}
	return goose.Create(nil, migrationsDir, name, migrationType)
}

func usage() {
	_, _ = fmt.Fprint(flags.Output(), usageText)
}

const usageText = `Usage: migrate [flags] COMMAND [args]
Examples:
    migrate status
    migrate up
    migrate create add_users_table sql

Flags:
    -dir string          Path to the migrations root within the embedded FS (default ".")

Commands:
    up                   Migrate the DB to the most recent version available
    up-by-one            Migrate the DB up by 1
    up-to VERSION        Migrate the DB to a specific VERSION
    down                 Roll back the version by 1
    down-to VERSION      Roll back to a specific VERSION
    redo                 Re-run the latest migration
    reset                Roll back all migrations
    status               Dump the migration status for the current DB
    version              Print the current version of the database
    create NAME [sql|go] Create a new migration file with the current timestamp
    fix                  Apply sequential ordering to migrations
`
