package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"tradieconnect/backend/internal/config"
	"tradieconnect/backend/internal/platform/database"
)

func main() {
	direction := flag.String("direction", "up", "migration direction: up or down")
	steps := flag.Int("steps", 0, "number of steps for up/down (0 means all)")
	path := flag.String("path", "file://migrations", "migration path")
	flag.Parse()

	cfg := config.Load()
	databaseURL := database.URL(cfg.Database)

	m, err := migrate.New(*path, databaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create migration instance: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		_, _ = m.Close()
	}()

	switch *direction {
	case "up":
		err = runUp(m, *steps)
	case "down":
		err = runDown(m, *steps)
	default:
		fmt.Fprintf(os.Stderr, "unsupported direction: %s\n", *direction)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "run migration: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("migration command completed successfully")
}

func runUp(m *migrate.Migrate, steps int) error {
	if steps > 0 {
		if err := m.Steps(steps); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return err
		}
		return nil
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}

func runDown(m *migrate.Migrate, steps int) error {
	if steps > 0 {
		if err := m.Steps(-steps); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return err
		}
		return nil
	}

	if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}
