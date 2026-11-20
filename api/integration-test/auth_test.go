package integration_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/request"
	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/response"
	"github.com/0sokrat0/marketplace/internal/entity"
)

func register(login, pass, repeat string) request.Register {
	return request.Register{Login: login, Password: pass, RepeatPassword: repeat}
}

func TestRegisterExistingUserSignsIn(t *testing.T) {
	s := newShop(t)
	s.signUp("alice")
	again := send[response.Auth](s.guest(), http.MethodPost, "/api/Auth/Register", register("alice", "secret1", "secret1"))
	expectEqual(t, again.Login, "alice")
}

func TestRegisterRejections(t *testing.T) {
	s := newShop(t)
	s.signUp("alice")

	cases := []struct {
		name string
		body request.Register
		code int
		text string
	}{
		{"чужой пароль", register("alice", "another1", "another1"), http.StatusUnauthorized, "Неверный логин или пароль"},
		{"пароли не совпадают", register("bob", "secret1", "secret2"), http.StatusBadRequest, "Пароли не совпадают"},
		{"короткий пароль", register("bob", "12345", "12345"), http.StatusBadRequest, "не короче 6"},
		{"короткий логин", register("ab", "secret1", "secret1"), http.StatusBadRequest, "Логин"},
		{"символы в логине", register("bo b", "secret1", "secret1"), http.StatusBadRequest, "Логин"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, text := s.guest().do(http.MethodPost, "/api/Auth/Register", c.body)
			expectStatus(t, code, c.code)

			if !strings.Contains(string(text), c.text) {
				t.Fatalf("текст %q не содержит %q", text, c.text)
			}
		})
	}
}

func TestLoginWrongPasswordIsRejected(t *testing.T) {
	s := newShop(t)
	badInput := "неверный"
	body := request.Login{Login: "admin", Password: badInput}
	expectStatus(t, s.guest().status(http.MethodPost, "/api/Auth/Login", body), http.StatusUnauthorized)
}

func TestNewUserGetsUserRoleAndHashedPassword(t *testing.T) {
	s := newShop(t)
	body := register("carol", "secret1", "secret1")
	auth := send[response.Auth](s.guest(), http.MethodPost, "/api/Auth/Register", body)
	expectEqual(t, auth.Role, entity.RoleUser)

	var hash string
	if err := s.db.QueryRowContext(context.Background(), `SELECT password_hash FROM user WHERE login = 'carol'`).Scan(&hash); err != nil {
		t.Fatal(err)
	}

	if hash == "secret1" || strings.Contains(hash, "secret1") {
		t.Fatalf("пароль хранится открытым текстом: %s", hash)
	}
}
