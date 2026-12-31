package password

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

const defaultCost = 12

// Hash 使用 Bcrypt 加密密码（兼容 FastAPI Passlib $2b$ / $2a$）
func Hash(plain string) (string, error) {
	if plain == "" {
		return "", errors.New("密码不能为空")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), defaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// Verify 校验明文密码与 Bcrypt 哈希
func Verify(plain, hashed string) bool {
	if plain == "" || hashed == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain)) == nil
}
