package migrations

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type MigrationFile struct {
	Version string
	Path    string
}

func Apply(ctx context.Context, pool *pgxpool.Pool, migrationsDir string) error {
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	var files []MigrationFile
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}
		// Берём версию как префикс до первого '_', например 001_init.sql -> 001.
		prefix := strings.SplitN(name, "_", 2)[0]
		files = append(files, MigrationFile{
			Version: prefix,
			Path:    filepath.Join(migrationsDir, name),
		})
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Path < files[j].Path
	})

	if len(files) == 0 {
		return fmt.Errorf("no migration files found in %q", migrationsDir)
	}

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version text PRIMARY KEY,
			applied_at timestamptz NOT NULL DEFAULT now()
		)
	`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	for _, f := range files {
		var exists bool
		err := pool.QueryRow(ctx, `SELECT true FROM schema_migrations WHERE version = $1`, f.Version).Scan(&exists)
		if err == nil && exists {
			continue
		}

		sqlBytes, err := os.ReadFile(f.Path)
		if err != nil {
			return fmt.Errorf("read migration file %q: %w", f.Path, err)
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin migration tx: %w", err)
		}

		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply migration %q: %w", f.Path, err)
		}

		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES($1)`, f.Version); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("record migration %q: %w", f.Path, err)
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit migration %q: %w", f.Path, err)
		}
	}

	return nil
}

