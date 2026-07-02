package database

import (
	"database/sql"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

// RunMigrations applies all pending .up.sql migrations from the provided fs.FS.
// Applied versions are tracked in schema_migrations.
func RunMigrations(db *sql.DB, migrationsFS fs.FS) error {
	if err := ensureMigrationsTable(db); err != nil {
		return fmt.Errorf("ensure migrations table: %w", err)
	}

	files, err := collectMigrations(migrationsFS)
	if err != nil {
		return err
	}

	for _, f := range files {
		applied, err := isMigrationApplied(db, f.version)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		sqlBytes, err := fs.ReadFile(migrationsFS, f.path)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", f.version, err)
		}
		if err := applyMigration(db, f.version, string(sqlBytes)); err != nil {
			return err
		}
	}
	return nil
}

func ensureMigrationsTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

func isMigrationApplied(db *sql.DB, version string) (bool, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = $1", version).Scan(&count)
	return count > 0, err
}

type migrationFile struct {
	version string
	path    string
}

func collectMigrations(migrationsFS fs.FS) ([]migrationFile, error) {
	entries, err := fs.ReadDir(migrationsFS, ".")
	if err != nil {
		return nil, err
	}

	var paths []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".up.sql") {
			paths = append(paths, e.Name())
		}
	}
	sort.Strings(paths)

	var files []migrationFile
	for _, p := range paths {
		base := strings.TrimSuffix(p, ".up.sql")
		parts := strings.SplitN(base, "_", 2)
		if len(parts) < 1 {
			continue
		}
		files = append(files, migrationFile{version: parts[0], path: p})
	}
	return files, nil
}

func applyMigration(db *sql.DB, version string, sql string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(sql); err != nil {
		return fmt.Errorf("exec migration %s: %w", version, err)
	}
	if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
		return fmt.Errorf("record migration %s: %w", version, err)
	}
	return tx.Commit()
}
