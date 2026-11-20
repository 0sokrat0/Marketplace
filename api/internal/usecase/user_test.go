package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/usecase"
	"github.com/0sokrat0/marketplace/internal/usecase/user"
	"github.com/0sokrat0/marketplace/pkg/jwt"
	"github.com/0sokrat0/marketplace/pkg/password"
	"go.uber.org/mock/gomock"
)

func newUser(t *testing.T) (usecase.User, *MockUserRepo) {
	t.Helper()

	repo := NewMockUserRepo(gomock.NewController(t))

	return user.New(repo, jwt.New("secret", "issuer", "audience", time.Hour)), repo
}

func TestUserRegisterValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                  string
		login, pass, repeated string
		want                  error
	}{
		{"short login", "ab", "secret1", "secret1", entity.ErrInvalidLogin},
		{"symbols in login", "bo b", "secret1", "secret1", entity.ErrInvalidLogin},
		{"short password", "bob", "12345", "12345", entity.ErrShortPassword},
		{"passwords differ", "bob", "secret1", "secret2", entity.ErrPasswordsDiffer},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc, _ := newUser(t)

			_, err := uc.Register(context.Background(), tc.login, tc.pass, tc.repeated)

			requireErr(t, err, tc.want)
		})
	}
}

func TestUserRegisterCreatesAccountWithHashedPassword(t *testing.T) {
	t.Parallel()

	uc, repo := newUser(t)

	repo.EXPECT().GetByLogin(gomock.Any(), "alice").Return(entity.User{}, entity.ErrUserNotFound)
	repo.EXPECT().Store(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, u *entity.User) error {
		if u.Role != entity.RoleUser || u.PasswordHash == "secret1" || !password.Verify("secret1", u.PasswordHash) {
			t.Fatalf("unexpected stored user: %+v", u)
		}

		u.ID = 7

		return nil
	})

	session, err := uc.Register(context.Background(), " alice ", "secret1", "secret1")

	requireNoErr(t, err)

	if session.Login != "alice" || session.Role != entity.RoleUser || session.Token == "" {
		t.Fatalf("unexpected session: %+v", session)
	}
}

func TestUserRegisterExistingUser(t *testing.T) {
	t.Parallel()

	hash, err := password.Hash("secret1")
	requireNoErr(t, err)

	tests := []struct {
		name string
		pass string
		want error
	}{
		{"same password signs in", "secret1", nil},
		{"another password is rejected", "another1", entity.ErrInvalidCredentials},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc, repo := newUser(t)

			repo.EXPECT().GetByLogin(gomock.Any(), "alice").
				Return(entity.User{ID: 1, Login: "alice", PasswordHash: hash, Role: entity.RoleUser}, nil)

			_, err := uc.Register(context.Background(), "alice", tc.pass, tc.pass)

			if tc.want == nil {
				requireNoErr(t, err)

				return
			}

			requireErr(t, err, tc.want)
		})
	}
}

func TestUserLogin(t *testing.T) {
	t.Parallel()

	hash, err := password.Hash("secret1")
	requireNoErr(t, err)

	tests := []struct {
		name string
		pass string
		repo error
		want error
	}{
		{"unknown login hides the reason", "secret1", entity.ErrUserNotFound, entity.ErrInvalidCredentials},
		{"wrong password", "another1", nil, entity.ErrInvalidCredentials},
		{"storage failure is not hidden", "secret1", errInternal, errInternal},
		{"success", "secret1", nil, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc, repo := newUser(t)

			repo.EXPECT().GetByLogin(gomock.Any(), "alice").
				Return(entity.User{ID: 1, Login: "alice", PasswordHash: hash, Role: entity.RoleUser}, tc.repo)

			session, err := uc.Login(context.Background(), "alice", tc.pass)

			if tc.want == nil {
				requireNoErr(t, err)

				if session.Token == "" {
					t.Fatal("empty token")
				}

				return
			}

			requireErr(t, err, tc.want)
		})
	}
}
