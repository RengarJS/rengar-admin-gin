package service

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"unicode/utf8"

	"rengari-admin-gin/internal/database"
	rsacrypto "rengari-admin-gin/internal/pkg/crypto"
	"rengari-admin-gin/internal/pkg/response"
)

const authRSAKeyPairRedisKey = "auth:rsa:keypair"

// PasswordCryptoService 密码传输 RSA 密钥管理与解密服务（与 FastAPI/NestJS/Spring Boot 共享 Redis 密钥对）
type PasswordCryptoService struct {
	redis *database.RedisClient

	mu               sync.RWMutex
	cachedPrivatePEM string
	cachedPrivateKey *rsa.PrivateKey
}

func NewPasswordCryptoService(redis *database.RedisClient) *PasswordCryptoService {
	return &PasswordCryptoService{redis: redis}
}

func (s *PasswordCryptoService) GetKeyPair(ctx context.Context) (*rsacrypto.KeyPair, error) {
	raw, exists, err := s.redis.Get(ctx, authRSAKeyPairRedisKey)
	if err != nil {
		return nil, err
	}
	if exists && raw != "" {
		return parseKeyPairJSON(raw)
	}

	generated, err := rsacrypto.GenerateKeyPairPEM()
	if err != nil {
		return nil, err
	}
	payloadBytes, err := json.Marshal(generated)
	if err != nil {
		return nil, err
	}

	created, err := s.redis.SetNX(ctx, authRSAKeyPairRedisKey, string(payloadBytes), 0)
	if err != nil {
		return nil, err
	}
	if created {
		return generated, nil
	}

	existing, exists, err := s.redis.Get(ctx, authRSAKeyPairRedisKey)
	if err != nil {
		return nil, err
	}
	if exists && existing != "" {
		return parseKeyPairJSON(existing)
	}
	return generated, nil
}

func (s *PasswordCryptoService) GetPublicKey(ctx context.Context) (string, error) {
	pair, err := s.GetKeyPair(ctx)
	if err != nil {
		return "", err
	}
	return pair.PublicKey, nil
}

func (s *PasswordCryptoService) DecryptPassword(
	ctx context.Context,
	ciphertext string,
	minLen int,
	maxLen int,
	fieldName string,
) (string, error) {
	pair, err := s.GetKeyPair(ctx)
	if err != nil {
		return "", err
	}

	privKey, err := s.getOrParsePrivateKey(pair.PrivateKey)
	if err != nil {
		return "", response.BadRequest("密码解密失败，请刷新页面后重试")
	}

	plain, err := rsacrypto.DecryptOAEP(ciphertext, privKey)
	if err != nil {
		return "", response.BadRequest("密码解密失败，请刷新页面后重试")
	}

	length := utf8.RuneCountInString(plain)
	if length < minLen || length > maxLen {
		return "", response.BadRequest(fmt.Sprintf("%s长度必须在%d到%d之间", fieldName, minLen, maxLen))
	}
	return plain, nil
}

func (s *PasswordCryptoService) getOrParsePrivateKey(privatePEM string) (*rsa.PrivateKey, error) {
	s.mu.RLock()
	if s.cachedPrivatePEM == privatePEM && s.cachedPrivateKey != nil {
		key := s.cachedPrivateKey
		s.mu.RUnlock()
		return key, nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cachedPrivatePEM == privatePEM && s.cachedPrivateKey != nil {
		return s.cachedPrivateKey, nil
	}
	key, err := rsacrypto.ParsePrivateKeyPEM(privatePEM)
	if err != nil {
		return nil, err
	}
	s.cachedPrivatePEM = privatePEM
	s.cachedPrivateKey = key
	return key, nil
}

func parseKeyPairJSON(raw string) (*rsacrypto.KeyPair, error) {
	var pair rsacrypto.KeyPair
	if err := json.Unmarshal([]byte(raw), &pair); err != nil {
		return nil, err
	}
	if pair.PublicKey == "" || pair.PrivateKey == "" {
		return nil, errors.New("invalid RSA keypair format in Redis")
	}
	return &pair, nil
}
