package database

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func RunMigrations() error {
	// ensure tracking table exists
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY
		)
	`)
	if err != nil {
		return err
	}

	migrationDir := "migrations"

	files, err := os.ReadDir(migrationDir)
	if err != nil {
		return err
	}

	for _, file := range files {
		name := file.Name()

		if !strings.HasSuffix(name, ".sql") {
			continue
		}

		var exists bool
		err := DB.Get(&exists,
			"SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)",
			name,
		)
		if err != nil {
			return err
		}

		if exists {
			continue // already applied
		}

		path := filepath.Join(migrationDir, name)
		sqlContent, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		fmt.Println("Applying migration:", name)

		_, err = DB.Exec(string(sqlContent))
		if err != nil {
			return fmt.Errorf("failed migration %s: %v", name, err)
		}

		_, err = DB.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", name)
		if err != nil {
			return err
		}
	}

	return nil
}
