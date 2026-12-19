package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

// APIToken represents a scoped Personal Access Token (PAT) for external scripts / mobile shortcuts.
type APIToken struct {
	ID          int64  `json:"id"`
	UserID      int64  `json:"user_id"`
	Name        string `json:"name"`
	TokenPrefix string `json:"token_prefix"`
	Scope       string `json:"scope"` // anydrop | readonly | full
	LastUsedAt  string `json:"last_used_at"`
	ExpiresAt   string `json:"expires_at"`
	CreatedAt   string `json:"created_at"`
}

// CreateAPITokenResult returns the newly minted raw token ONCE (never retrievable again).
type CreateAPITokenResult struct {
	Token    APIToken `json:"token"`
	RawToken string   `json:"raw_token"`
}

// CreateAPIToken generates a `my_pat_...` token, persists its SHA-256 hash, and returns the raw value once.
func (s *Store) CreateAPIToken(ctx context.Context, userID int64, name, scope string, expireDays int) (*CreateAPITokenResult, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 64 {
		return nil, errors.New("令牌名称长度需在 1 到 64 个字符之间")
	}
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope == "" {
		scope = "anydrop"
	}
	switch scope {
	case "anydrop", "readonly", "full":
	default:
		return nil, errors.New("令牌权限仅支持 anydrop / readonly / full")
	}

	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	rawToken := "my_pat_" + hex.EncodeToString(buf)
	prefix := rawToken[:15]
	hash := hashAPIToken(rawToken)

	now := time.Now().UTC()
	expiresStr := ""
	if expireDays > 0 {
		expiresStr = now.Add(time.Duration(expireDays) * 24 * time.Hour).Format(time.RFC3339)
	}
	nowStr := now.Format(time.RFC3339)

	res, err := s.db.ExecContext(ctx,
		`INSERT INTO api_tokens (user_id, name, token_prefix, token_hash, scope, last_used_at, expires_at, created_at)
		 VALUES (?, ?, ?, ?, ?, '', ?, ?)`,
		userID, name, prefix, hash, scope, expiresStr, nowStr,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &CreateAPITokenResult{
		RawToken: rawToken,
		Token: APIToken{
			ID:          id,
			UserID:      userID,
			Name:        name,
			TokenPrefix: prefix,
			Scope:       scope,
			ExpiresAt:   expiresStr,
			CreatedAt:   nowStr,
		},
	}, nil
}

// ListAPITokens lists all PATs belonging to userID (hashes are never returned).
func (s *Store) ListAPITokens(ctx context.Context, userID int64) ([]APIToken, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, name, token_prefix, scope, last_used_at, expires_at, created_at
		 FROM api_tokens
		 WHERE user_id = ?
		 ORDER BY id DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]APIToken, 0)
	for rows.Next() {
		var tok APIToken
		if err := rows.Scan(&tok.ID, &tok.UserID, &tok.Name, &tok.TokenPrefix, &tok.Scope, &tok.LastUsedAt, &tok.ExpiresAt, &tok.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, tok)
	}
	return out, rows.Err()
}

// DeleteAPIToken revokes a PAT immediately.
func (s *Store) DeleteAPIToken(ctx context.Context, userID, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM api_tokens WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return ErrNotFound
	}
	return nil
}

// ValidateAPIToken verifies a raw PAT and returns the associated user + scope.
func (s *Store) ValidateAPIToken(ctx context.Context, rawToken string) (*User, string, error) {
	if !strings.HasPrefix(rawToken, "my_pat_") {
		return nil, "", ErrSessionExpired
	}
	hash := hashAPIToken(rawToken)
	var u User
	var tokenID int64
	var scope, expiresStr, createdStr, updatedStr string
	err := s.db.QueryRowContext(ctx,
		`SELECT t.id, t.scope, t.expires_at, u.id, u.username, u.display_name, u.created_at, u.updated_at
		 FROM api_tokens t
		 JOIN users u ON u.id = t.user_id
		 WHERE t.token_hash = ?`,
		hash,
	).Scan(&tokenID, &scope, &expiresStr, &u.ID, &u.Username, &u.DisplayName, &createdStr, &updatedStr)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrSessionExpired
	}
	if err != nil {
		return nil, "", err
	}
	if expiresStr != "" {
		if exp, err := time.Parse(time.RFC3339, expiresStr); err == nil && time.Now().UTC().After(exp) {
			return nil, "", ErrSessionExpired
		}
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = ? WHERE id = ?`, time.Now().UTC().Format(time.RFC3339), tokenID)
	u.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
	u.UpdatedAt, _ = time.Parse(time.RFC3339, updatedStr)
	return &u, scope, nil
}

func hashAPIToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
