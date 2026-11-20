package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

const _upSuffix = ".up.sql"

func (s *SQLite) Migrate(ctx context.Context, fsys fs.FS) error {
	if _, err := s.DB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations(version TEXT PRIMARY KEY)`); err != nil {
		return fmt.Errorf("sqlite - Migrate - create schema_migrations: %w", err)
	}

	files, err := fs.Glob(fsys, "*"+_upSuffix)
	if err != nil {
		return fmt.Errorf("sqlite - Migrate - fs.Glob: %w", err)
	}

	slices.Sort(files)

	for _, file := range files {
		if err := s.apply(ctx, fsys, file); err != nil {
			return err
		}
	}

	return nil
}

func (s *SQLite) apply(ctx context.Context, fsys fs.FS, file string) error {
	version := strings.TrimSuffix(file, _upSuffix)

	applied, err := s.Exists(ctx, `SELECT 1 FROM schema_migrations WHERE version = ?`, version)
	if err != nil || applied {
		return err
	}

	script, err := fs.ReadFile(fsys, file)
	if err != nil {
		return fmt.Errorf("sqlite - apply - fs.ReadFile: %w", err)
	}

	return s.InTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, string(script)); err != nil {
			return fmt.Errorf("sqlite - apply - %s: %w", file, err)
		}

		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version) VALUES(?)`, version); err != nil {
			return fmt.Errorf("sqlite - apply - record %s: %w", file, err)
		}

		return nil
	})
}
