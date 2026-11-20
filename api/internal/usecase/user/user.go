package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/repo"
	"github.com/0sokrat0/marketplace/internal/usecase"
	"github.com/0sokrat0/marketplace/pkg/jwt"
	"github.com/0sokrat0/marketplace/pkg/password"
)

const (
	_minLoginLen    = 3
	_maxLoginLen    = 32
	_minPasswordLen = 6
)

type UseCase struct {
	repo repo.UserRepo
	jwt  *jwt.Manager
}

func New(r repo.UserRepo, j *jwt.Manager) usecase.User {
	return &UseCase{repo: r, jwt: j}
}

func validLogin(login string) bool {
	if n := utf8.RuneCountInString(login); n < _minLoginLen || n > _maxLoginLen {
		return false
	}

	for _, c := range login {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '_' {
			return false
		}
	}

	return true
}

func validate(login, pass, repeat string) error {
	switch {
	case !validLogin(login):
		return entity.ErrInvalidLogin
	case utf8.RuneCountInString(pass) < _minPasswordLen:
		return entity.ErrShortPassword
	case pass != repeat:
		return entity.ErrPasswordsDiffer
	}

	return nil
}

func (uc *UseCase) session(user entity.User, pass string) (entity.Session, error) {
	if !password.Verify(pass, user.PasswordHash) {
		return entity.Session{}, entity.ErrInvalidCredentials
	}

	token, err := uc.jwt.GenerateToken(user.ID, user.Role)
	if err != nil {
		return entity.Session{}, fmt.Errorf("UserUseCase - session - uc.jwt.GenerateToken: %w", err)
	}

	return entity.Session{Token: token, Login: user.Login, Role: user.Role}, nil
}

func (uc *UseCase) Register(ctx context.Context, login, pass, repeat string) (entity.Session, error) {
	login = strings.TrimSpace(login)

	if err := validate(login, pass, repeat); err != nil {
		return entity.Session{}, err
	}

	existing, err := uc.repo.GetByLogin(ctx, login)
	if err == nil {
		return uc.session(existing, pass)
	}

	if !errors.Is(err, entity.ErrUserNotFound) {
		return entity.Session{}, fmt.Errorf("UserUseCase - Register - uc.repo.GetByLogin: %w", err)
	}

	hash, err := password.Hash(pass)
	if err != nil {
		return entity.Session{}, fmt.Errorf("UserUseCase - Register - password.Hash: %w", err)
	}

	user := entity.User{Login: login, PasswordHash: hash, Role: entity.RoleUser}

	if err := uc.repo.Store(ctx, &user); err != nil {
		return entity.Session{}, fmt.Errorf("UserUseCase - Register - uc.repo.Store: %w", err)
	}

	return uc.session(user, pass)
}

func (uc *UseCase) Login(ctx context.Context, login, pass string) (entity.Session, error) {
	user, err := uc.repo.GetByLogin(ctx, strings.TrimSpace(login))
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			return entity.Session{}, entity.ErrInvalidCredentials
		}

		return entity.Session{}, fmt.Errorf("UserUseCase - Login - uc.repo.GetByLogin: %w", err)
	}

	return uc.session(user, pass)
}
