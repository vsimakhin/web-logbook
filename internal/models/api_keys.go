package models

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"
)

// HashAPIKey returns the hex-encoded SHA-256 hash of a raw API key.
func HashAPIKey(rawKey string) string {
	sum := sha256.Sum256([]byte(rawKey))
	return hex.EncodeToString(sum[:])
}

// GenerateAPIKey creates a new random API key, its display prefix, and its SHA-256 hash.
func GenerateAPIKey() (rawKey, keyPrefix, keyHash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", "", err
	}

	rawKey = APIKeyPrefix + base64.RawURLEncoding.EncodeToString(b)
	keyPrefix = rawKey[:12]
	keyHash = HashAPIKey(rawKey)
	return rawKey, keyPrefix, keyHash, nil
}

// GetAPIKeys returns all configured API keys ordered by creation time descending.
func (m *DBModel) GetAPIKeys() (keys []APIKey, err error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	query := `SELECT uuid, name, key_prefix, scope, created_at, IFNULL(last_used_at, '')
		FROM api_keys ORDER BY created_at DESC`
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var k APIKey
		if err = rows.Scan(&k.UUID, &k.Name, &k.KeyPrefix, &k.Scope, &k.CreatedAt, &k.LastUsedAt); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return keys, nil
}

// InsertAPIKey stores a new hashed API key in the database.
func (m *DBModel) InsertAPIKey(key APIKey, keyHash string) error {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	query := `INSERT INTO api_keys (uuid, name, key_hash, key_prefix, scope, created_at, last_used_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := m.DB.ExecContext(ctx, query,
		key.UUID, key.Name, keyHash, key.KeyPrefix, key.Scope, key.CreatedAt, key.LastUsedAt)
	return err
}

// DeleteAPIKey revokes an API key by its UUID.
func (m *DBModel) DeleteAPIKey(uuid string) error {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	query := "DELETE FROM api_keys WHERE uuid = ?"
	_, err := m.DB.ExecContext(ctx, query, uuid)
	return err
}

// VerifyAPIKey validates a raw API key against the database and updates its last_used_at timestamp.
func (m *DBModel) VerifyAPIKey(rawKey string) (APIKey, error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	keyHash := HashAPIKey(rawKey)
	query := `SELECT uuid, name, key_prefix, scope, created_at, IFNULL(last_used_at, '')
		FROM api_keys WHERE key_hash = ?`

	var k APIKey
	err := m.DB.QueryRowContext(ctx, query, keyHash).Scan(
		&k.UUID, &k.Name, &k.KeyPrefix, &k.Scope, &k.CreatedAt, &k.LastUsedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return APIKey{}, errors.New("invalid api key")
		}
		return APIKey{}, err
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	if k.LastUsedAt != now {
		_, _ = m.DB.ExecContext(ctx, "UPDATE api_keys SET last_used_at = ? WHERE uuid = ?", now, k.UUID)
		k.LastUsedAt = now
	}

	return k, nil
}
