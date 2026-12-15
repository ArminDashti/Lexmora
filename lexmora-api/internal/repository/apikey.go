package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/google/uuid"
)

type ApiKeyRepository struct {
	conn *sql.DB
}

func NewApiKeyRepository(conn *sql.DB) *ApiKeyRepository {
	return &ApiKeyRepository{conn: conn}
}

const apiKeyColumns = `id, user_id, name, key_prefix, last_used_at, created_at`

func scanApiKey(scanner interface{ Scan(dest ...any) error }) (*domain.ApiKey, error) {
	var k domain.ApiKey
	var lastUsed sql.NullTime
	if err := scanner.Scan(&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, &lastUsed, &k.CreatedAt); err != nil {
		return nil, err
	}
	if lastUsed.Valid {
		t := lastUsed.Time
		k.LastUsedAt = &t
	}
	return &k, nil
}

func (r *ApiKeyRepository) Create(ctx context.Context, userID uuid.UUID, name, keyHash, keyPrefix string) (*domain.ApiKey, error) {
	row := r.conn.QueryRowContext(ctx, `
		INSERT INTO api_keys (id, user_id, name, key_hash, key_prefix)
		VALUES (?, ?, ?, ?, ?)
		RETURNING `+apiKeyColumns, uuid.New(), userID.String(), name, keyHash, keyPrefix)
	k, err := scanApiKey(row)
	if err != nil {
		return nil, fmt.Errorf("create api key: %w", err)
	}
	return k, nil
}

func (r *ApiKeyRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.ApiKey, error) {
	rows, err := r.conn.QueryContext(ctx, `
		SELECT `+apiKeyColumns+`
		FROM api_keys
		WHERE user_id = ?
		ORDER BY created_at DESC, rowid DESC
	`, userID.String())
	if err != nil {
		return nil, fmt.Errorf("list api keys: %w", err)
	}
	defer rows.Close()

	keys := []domain.ApiKey{}
	for rows.Next() {
		k, err := scanApiKey(rows)
		if err != nil {
			return nil, fmt.Errorf("list api keys: %w", err)
		}
		keys = append(keys, *k)
	}
	return keys, rows.Err()
}

// GetByHash looks a key up by its stored token hash (authentication path).
func (r *ApiKeyRepository) GetByHash(ctx context.Context, keyHash string) (*domain.ApiKey, error) {
	row := r.conn.QueryRowContext(ctx, `SELECT `+apiKeyColumns+` FROM api_keys WHERE key_hash = ?`, keyHash)
	k, err := scanApiKey(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get api key: %w", err)
	}
	return k, nil
}

// Delete revokes a key owned by userID; another user's key reads as not found.
func (r *ApiKeyRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	res, err := r.conn.ExecContext(ctx, `DELETE FROM api_keys WHERE id = ? AND user_id = ?`, id.String(), userID.String())
	if err != nil {
		return fmt.Errorf("delete api key: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ApiKeyRepository) TouchLastUsed(ctx context.Context, id uuid.UUID) error {
	_, err := r.conn.ExecContext(ctx, `
		UPDATE api_keys SET last_used_at = strftime('%Y-%m-%d %H:%M:%f', 'now') WHERE id = ?
	`, id.String())
	return err
}
