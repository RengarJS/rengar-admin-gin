package tokenutil

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"rengari-admin-gin/internal/config"
	"rengari-admin-gin/internal/database"
)

type TokenPayload struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

type Manager struct {
	ttl   time.Duration
	redis *database.RedisClient
}

func NewManager(cfg config.TokenConfig, redisClient *database.RedisClient) *Manager {
	return &Manager{ttl: time.Duration(cfg.ExpireMinutes) * time.Minute, redis: redisClient}
}

func userTokensKey(id int) string { return fmt.Sprintf("user_tokens:%d", id) }

func digest(token string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(token))) }

func (m *Manager) CreateToken(ctx context.Context, userID int, username string) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)
	hash := digest(token)
	data, err := json.Marshal(TokenPayload{ID: userID, Username: username})
	if err != nil {
		return "", err
	}
	if err := m.redis.Set(ctx, "valid_token:"+hash, string(data), m.ttl); err != nil {
		return "", err
	}
	if err := m.redis.SAddWithExpire(ctx, userTokensKey(userID), m.ttl, hash); err != nil {
		return "", err
	}
	return token, nil
}

func (m *Manager) VerifyToken(ctx context.Context, token string) (*TokenPayload, error) {
	if len(token) != 64 {
		return nil, errors.New("invalid token")
	}
	hash := digest(token)
	raw, ok, err := m.redis.Get(ctx, "valid_token:"+hash)
	if err != nil {
		return nil, err
	}
	var data TokenPayload
	if !ok || json.Unmarshal([]byte(raw), &data) != nil || data.ID <= 0 || data.Username == "" {
		return nil, errors.New("invalid or expired token")
	}
	active, err := m.redis.SIsMember(ctx, userTokensKey(data.ID), hash)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, errors.New("revoked token")
	}
	return &data, nil
}

func (m *Manager) InvalidateTokens(ctx context.Context, userID int) error {
	key := userTokensKey(userID)
	hashes, err := m.redis.SMembers(ctx, key)
	if err != nil {
		return err
	}
	keys := []string{key}
	for _, hash := range hashes {
		keys = append(keys, "valid_token:"+hash)
	}
	return m.redis.Delete(ctx, keys...)
}
