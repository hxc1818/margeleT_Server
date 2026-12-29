package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
)

// SetKV stores arbitrary JSON state for a user under (namespace, key).
func (s *Store) SetKV(ctx context.Context, userID int64, namespace, key string, val any) error {
	b, err := json.Marshal(val)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO user_kv (user_id, namespace, key, value_json, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (user_id, namespace, key) DO UPDATE
		SET value_json = EXCLUDED.value_json, updated_at = NOW()
	`, userID, namespace, key, b)
	return err
}

// GetKV reads JSON state for a user under (namespace, key). Returns false if absent.
func (s *Store) GetKV(ctx context.Context, userID int64, namespace, key string, dst any) (bool, error) {
	var raw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT value_json FROM user_kv WHERE user_id = $1 AND namespace = $2 AND key = $3
	`, userID, namespace, key).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if dst != nil {
		if err := json.Unmarshal(raw, dst); err != nil {
			return false, err
		}
	}
	return true, nil
}

// ListKV lists all keys/values in a namespace for a user.
func (s *Store) ListKV(ctx context.Context, userID int64, namespace string) (map[string]json.RawMessage, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT key, value_json FROM user_kv WHERE user_id = $1 AND namespace = $2 ORDER BY updated_at DESC
	`, userID, namespace)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]json.RawMessage)
	for rows.Next() {
		var k string
		var v json.RawMessage
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// DeleteKV deletes a key in user_kv.
func (s *Store) DeleteKV(ctx context.Context, userID int64, namespace, key string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM user_kv WHERE user_id = $1 AND namespace = $2 AND key = $3`, userID, namespace, key)
	return err
}

// RegisterDevice stores a push token in account_devices.
func (s *Store) RegisterDevice(ctx context.Context, userID int64, tokenType int32, token string, appSandbox bool, secret []byte, otherUIDs []int64) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO account_devices (user_id, token_type, token, app_sandbox, secret, other_uids, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (user_id, token_type, token) DO UPDATE
		SET app_sandbox = EXCLUDED.app_sandbox, secret = EXCLUDED.secret, other_uids = EXCLUDED.other_uids, updated_at = NOW()
	`, userID, tokenType, token, appSandbox, secret, otherUIDs)
	return err
}

// UnregisterDevice removes a push token.
func (s *Store) UnregisterDevice(ctx context.Context, userID int64, tokenType int32, token string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM account_devices WHERE user_id = $1 AND token_type = $2 AND token = $3`, userID, tokenType, token)
	return err
}

// QueryBotByToken looks up a bot's user_id by its Bot API token.
func (s *Store) QueryBotByToken(ctx context.Context, token string, dstUserID *int64) error {
	err := s.pool.QueryRow(ctx, `SELECT user_id FROM bots WHERE token = $1`, token).Scan(dstUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}
