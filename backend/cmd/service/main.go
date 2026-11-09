package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/app"
	"strings"
	"syscall"
)

var version = "development"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to start service: %+v\n", err)
		os.Exit(1)
	}
}

func run() error {
	fs := flag.NewFlagSet("service", flag.ContinueOnError)
	components := fs.String("components", "all", "comma-separated components to run: all | api | kafka | rmq | <group>.<name>")
	if err := fs.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return app.Run(ctx, version, strings.Split(*components, ","))
}
