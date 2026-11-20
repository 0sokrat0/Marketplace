package integration_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/0sokrat0/marketplace/internal/app"
	"github.com/0sokrat0/marketplace/pkg/jwt"
	"github.com/0sokrat0/marketplace/pkg/sqlite"
	_ "modernc.org/sqlite"
)

const (
	pens        = 1
	mug         = 5
	speaker     = 10
	cable       = 9
	lamp        = 7
	outOfStock  = 12
	withdrawn   = 13
	electronics = 3
	pickupPoint = 1
)

type shop struct {
	t   *testing.T
	url string
	db  *sql.DB
}

type client struct {
	shop  *shop
	token string
}

type silentLogger struct{}

func (silentLogger) Info(string, ...any) {}
func (silentLogger) Error(error, string) {}
func (silentLogger) Fatal(error)         {}

func newShop(t *testing.T) *shop {
	t.Helper()

	db, err := sqlite.New(filepath.Join(t.TempDir(), "shop.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	if err := db.Migrate(context.Background(), os.DirFS("../migrations")); err != nil {
		t.Fatal(err)
	}

	jwtManager := jwt.New("test-secret", "Marketplace", "MarketplaceClient", time.Hour)
	server := httptest.NewServer(app.NewHandler(db, jwtManager, silentLogger{}))
	t.Cleanup(server.Close)

	return &shop{t: t, url: server.URL, db: db.DB}
}

func (s *shop) guest() *client { return &client{shop: s} }

func (s *shop) signIn(login, pass string) *client {
	s.t.Helper()

	body := map[string]string{"login": login, "password": pass}
	auth := send[struct{ Token string }](s.guest(), http.MethodPost, "/api/Auth/Login", body)

	return &client{shop: s, token: auth.Token}
}

func (s *shop) signUp(login string) *client {
	s.t.Helper()

	body := map[string]string{"login": login, "password": "secret1", "repeatPassword": "secret1"}
	auth := send[struct{ Token string }](s.guest(), http.MethodPost, "/api/Auth/Register", body)

	return &client{shop: s, token: auth.Token}
}

func (s *shop) admin() *client { return s.signIn("admin", "admin123") }

func (c *client) do(method, path string, body any) (status int, data []byte) {
	c.shop.t.Helper()

	payload, err := json.Marshal(body)
	if err != nil {
		c.shop.t.Fatal(err)
	}

	req, err := http.NewRequestWithContext(context.Background(), method, c.shop.url+path, bytes.NewReader(payload))
	if err != nil {
		c.shop.t.Fatal(err)
	}

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.shop.t.Fatal(err)
	}
	defer resp.Body.Close()

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		c.shop.t.Fatal(err)
	}

	return resp.StatusCode, data
}

func (c *client) status(method, path string, body any) int {
	c.shop.t.Helper()
	code, _ := c.do(method, path, body)

	return code
}

func send[T any](c *client, method, path string, body any) T {
	c.shop.t.Helper()

	code, data := c.do(method, path, body)
	if code != http.StatusOK {
		c.shop.t.Fatalf("%s %s: статус %d: %s", method, path, code, data)
	}

	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		c.shop.t.Fatalf("%s %s: %v: %s", method, path, err, data)
	}

	return result
}

func get[T any](c *client, path string) T { return send[T](c, http.MethodGet, path, nil) }

func expectStatus(t *testing.T, got, want int) {
	t.Helper()

	if got != want {
		t.Fatalf("статус %d, ожидали %d", got, want)
	}
}

func expectEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()

	if got != want {
		t.Fatalf("получили %v, ожидали %v", got, want)
	}
}
