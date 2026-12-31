package jwtutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"rengari-admin-gin/internal/config"
	"rengari-admin-gin/internal/database"

	"github.com/golang-jwt/jwt/v5"
)

const (
	validTokenKeyPrefix = "valid_token:"
	userTokensKeyPrefix = "user_tokens:"
)

// TokenPayload JWT 解析后的载荷信息
type TokenPayload struct {
	ID       int
	Username string
	JTI      string
}

type Claims struct {
	ID int `json:"id"`
	jwt.RegisteredClaims
}

// Manager JWT 签发、验证与 Redis 会话撤销管理器（与 FastAPI 保持 1:1 键名与载荷契约）
type Manager struct {
	secret        []byte
	signingMethod jwt.SigningMethod
	expireMinutes int
	redis         *database.RedisClient
}

func NewManager(cfg config.JWTConfig, redisClient *database.RedisClient) (*Manager, error) {
	var method jwt.SigningMethod
	switch cfg.Algorithm {
	case "HS256", "":
		method = jwt.SigningMethodHS256
	case "HS384":
		method = jwt.SigningMethodHS384
	case "HS512":
		method = jwt.SigningMethodHS512
	default:
		return nil, fmt.Errorf("unsupported jwt algorithm: %s", cfg.Algorithm)
	}
	return &Manager{
		secret:        []byte(cfg.SecretKey),
		signingMethod: method,
		expireMinutes: cfg.ExpireMinutes,
		redis:         redisClient,
	}, nil
}

func validTokenKey(userID int, jti string) string {
	return fmt.Sprintf("%s%d:%s", validTokenKeyPrefix, userID, jti)
}

func userTokensKey(userID int) string {
	return fmt.Sprintf("%s%d", userTokensKeyPrefix, userID)
}

func randomJTI() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// CreateToken 签发 JWT 并在 Redis 登记有效会话
func (m *Manager) CreateToken(ctx context.Context, userID int, username string) (string, error) {
	jti, err := randomJTI()
	if err != nil {
		return "", err
	}

	now := time.Now().UTC()
	expire := now.Add(time.Duration(m.expireMinutes) * time.Minute)
	ttl := expire.Sub(now)
	if ttl < time.Second {
		ttl = time.Second
	}

	claims := Claims{
		ID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   username,
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(expire),
		},
	}

	token := jwt.NewWithClaims(m.signingMethod, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", err
	}

	if err := m.redis.Set(ctx, validTokenKey(userID, jti), "1", ttl); err != nil {
		return "", err
	}
	if err := m.redis.SAddWithExpire(ctx, userTokensKey(userID), ttl, jti); err != nil {
		return "", err
	}

	return signed, nil
}

// VerifyToken 验证 JWT 签名、过期时间以及 Redis 中的有效会话状态
func (m *Manager) VerifyToken(ctx context.Context, tokenStr string) (*TokenPayload, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(
		tokenStr,
		claims,
		func(t *jwt.Token) (any, error) {
			if t.Method.Alg() != m.signingMethod.Alg() {
				return nil, fmt.Errorf("unexpected signing method: %s", t.Method.Alg())
			}
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{m.signingMethod.Alg()}),
	)
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	if claims.ID <= 0 || claims.Subject == "" || claims.RegisteredClaims.ID == "" {
		return nil, errors.New("invalid token claims")
	}

	exists, err := m.redis.Exists(ctx, validTokenKey(claims.ID, claims.RegisteredClaims.ID))
	if err != nil || !exists {
		return nil, errors.New("token revoked or expired")
	}

	return &TokenPayload{
		ID:       claims.ID,
		Username: claims.Subject,
		JTI:      claims.RegisteredClaims.ID,
	}, nil
}

// InvalidateTokens 精准撤销指定用户的全部有效会话（不扫描键空间）
func (m *Manager) InvalidateTokens(ctx context.Context, userID int) error {
	setKey := userTokensKey(userID)
	jtis, err := m.redis.SMembers(ctx, setKey)
	if err != nil {
		return err
	}

	keysToDelete := make([]string, 0, len(jtis)+1)
	for _, jti := range jtis {
		keysToDelete = append(keysToDelete, validTokenKey(userID, jti))
	}
	keysToDelete = append(keysToDelete, setKey)

	return m.redis.Delete(ctx, keysToDelete...)
}
