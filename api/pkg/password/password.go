package password

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

const (
	_iterations = 100_000
	_saltSize   = 16
	_keySize    = 32
	_parts      = 3
)

func derive(pass string, salt []byte, iterations int) ([]byte, error) {
	key, err := pbkdf2.Key(sha256.New, pass, salt, iterations, _keySize)
	if err != nil {
		return nil, fmt.Errorf("password - derive - pbkdf2.Key: %w", err)
	}

	return key, nil
}

func Hash(pass string) (string, error) {
	salt := make([]byte, _saltSize)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("password - Hash - rand.Read: %w", err)
	}

	key, err := derive(pass, salt, _iterations)
	if err != nil {
		return "", err
	}

	enc := base64.StdEncoding

	return fmt.Sprintf("%d.%s.%s", _iterations, enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

func Verify(pass, hash string) bool {
	parts := strings.Split(hash, ".")
	if len(parts) != _parts {
		return false
	}

	iterations, errIter := strconv.Atoi(parts[0])
	salt, errSalt := base64.StdEncoding.DecodeString(parts[1])
	want, errWant := base64.StdEncoding.DecodeString(parts[2])

	if errIter != nil || errSalt != nil || errWant != nil {
		return false
	}

	key, err := derive(pass, salt, iterations)
	if err != nil {
		return false
	}

	return subtle.ConstantTimeCompare(key, want) == 1
}
