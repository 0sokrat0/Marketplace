package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const _parts = 3

var ErrInvalidToken = errors.New("invalid token")

type Claims struct {
	UserID int    `json:"sub"`
	Role   string `json:"role"`
	Iss    string `json:"iss"`
	Aud    string `json:"aud"`
	Exp    int64  `json:"exp"`
}

type Manager struct {
	secret   []byte
	issuer   string
	audience string
	duration time.Duration
}

func New(secret, issuer, audience string, duration time.Duration) *Manager {
	return &Manager{secret: []byte(secret), issuer: issuer, audience: audience, duration: duration}
}

func (m *Manager) sign(data string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(data))

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (m *Manager) GenerateToken(userID int, role string) (string, error) {
	payload, err := json.Marshal(Claims{
		UserID: userID,
		Role:   role,
		Iss:    m.issuer,
		Aud:    m.audience,
		Exp:    time.Now().Add(m.duration).Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("jwt - GenerateToken - json.Marshal: %w", err)
	}

	enc := base64.RawURLEncoding
	data := enc.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + enc.EncodeToString(payload)

	return data + "." + m.sign(data), nil
}

func (m *Manager) ParseToken(token string) (Claims, error) {
	var claims Claims

	parts := strings.Split(token, ".")
	if len(parts) != _parts || !hmac.Equal([]byte(m.sign(parts[0]+"."+parts[1])), []byte(parts[2])) {
		return claims, ErrInvalidToken
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return claims, fmt.Errorf("jwt - ParseToken - DecodeString: %w", ErrInvalidToken)
	}

	if err := json.Unmarshal(payload, &claims); err != nil {
		return claims, fmt.Errorf("jwt - ParseToken - json.Unmarshal: %w", ErrInvalidToken)
	}

	if claims.Iss != m.issuer || claims.Aud != m.audience || time.Now().Unix() >= claims.Exp {
		return claims, ErrInvalidToken
	}

	return claims, nil
}
