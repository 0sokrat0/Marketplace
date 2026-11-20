package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/repo"
	"github.com/0sokrat0/marketplace/pkg/sqlite"
)

type Repo struct {
	*sqlite.SQLite
}

func New(db *sqlite.SQLite) repo.UserRepo {
	return &Repo{db}
}

func (r *Repo) Store(ctx context.Context, user *entity.User) error {
	res, err := r.DB.ExecContext(ctx, `INSERT INTO user(login, password_hash, role_id)
		VALUES(?, ?, (SELECT id FROM role WHERE name = ?))`, user.Login, user.PasswordHash, user.Role)
	if err != nil {
		return fmt.Errorf("UserRepo - Store - r.DB.ExecContext: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("UserRepo - Store - res.LastInsertId: %w", err)
	}

	user.ID = int(id)

	return nil
}

func (r *Repo) GetByLogin(ctx context.Context, login string) (entity.User, error) {
	var user entity.User

	err := r.DB.QueryRowContext(ctx, `SELECT u.id, u.login, u.password_hash, r.name FROM user u
		JOIN role r ON r.id = u.role_id WHERE u.login = ?`, login).
		Scan(&user.ID, &user.Login, &user.PasswordHash, &user.Role)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.User{}, entity.ErrUserNotFound
		}

		return entity.User{}, fmt.Errorf("UserRepo - GetByLogin - r.DB.QueryRowContext: %w", err)
	}

	return user, nil
}
