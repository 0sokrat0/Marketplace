package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const _defaultMaxConns = 1

type SQLite struct {
	DB *sql.DB
}

func New(path string) (*SQLite, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("sqlite - New - sql.Open: %w", err)
	}

	db.SetMaxOpenConns(_defaultMaxConns)

	return &SQLite{DB: db}, nil
}

func (s *SQLite) Close() error {
	return s.DB.Close()
}

func (s *SQLite) InTx(ctx context.Context, f func(*sql.Tx) error) (err error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sqlite - InTx - s.DB.BeginTx: %w", err)
	}

	defer func() {
		recovered := recover()
		if err != nil || recovered != nil {
			err = errors.Join(err, rollback(tx))
		}

		if recovered != nil {
			panic(recovered)
		}
	}()

	if err := f(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sqlite - InTx - tx.Commit: %w", err)
	}

	return nil
}

func rollback(tx *sql.Tx) error {
	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		return fmt.Errorf("sqlite - rollback - tx.Rollback: %w", err)
	}

	return nil
}

func (s *SQLite) Exists(ctx context.Context, query string, args ...any) (bool, error) {
	var found bool

	err := s.DB.QueryRowContext(ctx, `SELECT EXISTS(`+query+`)`, args...).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("sqlite - Exists - s.DB.QueryRowContext: %w", err)
	}

	return found, nil
}

func RequireAffected(res sql.Result, err, notFound error) error {
	if err != nil {
		return fmt.Errorf("sqlite - RequireAffected - exec: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite - RequireAffected - res.RowsAffected: %w", err)
	}

	if n == 0 {
		return notFound
	}

	return nil
}
