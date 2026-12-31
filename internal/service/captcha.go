package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"math"
	"math/big"
	"time"

	"rengari-admin-gin/internal/database"
	"rengari-admin-gin/internal/dto"
	"rengari-admin-gin/internal/pkg/captcha"
	"rengari-admin-gin/internal/pkg/response"
)

const (
	captchaIDAlphabet      = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	captchaKeyPrefix       = "captcha:"
	captchaTokenKeyPrefix  = "captcha:token:"
	captchaTTL             = 120 * time.Second
	captchaTokenTTL        = 120 * time.Second
	captchaTolerancePx     = 5.0
	minDragDurationMs      = 150.0
	maxDragDurationMs      = 15000.0
	minTrailPoints         = 3
)

type storedCaptcha struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type CaptchaService struct {
	redis *database.RedisClient
}

func NewCaptchaService(redisClient *database.RedisClient) *CaptchaService {
	return &CaptchaService{redis: redisClient}
}

func randomAlphaNum(length int) (string, error) {
	b := make([]byte, length)
	maxIdx := big.NewInt(int64(len(captchaIDAlphabet)))
	for i := range b {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", err
		}
		b[i] = captchaIDAlphabet[n.Int64()]
	}
	return string(b), nil
}

func (s *CaptchaService) Generate(ctx context.Context) (*dto.CaptchaGenerateResponse, error) {
	captchaID, err := randomAlphaNum(32)
	if err != nil {
		return nil, err
	}

	slider, err := captcha.GenerateSliderImages()
	if err != nil {
		return nil, err
	}

	payload, err := json.Marshal(storedCaptcha{
		X: float64(slider.X),
		Y: float64(slider.Y),
	})
	if err != nil {
		return nil, err
	}

	if err := s.redis.Set(ctx, captchaKeyPrefix+captchaID, string(payload), captchaTTL); err != nil {
		return nil, err
	}

	return &dto.CaptchaGenerateResponse{
		CaptchaID:       captchaID,
		BackgroundImage: slider.BackgroundImage,
		PuzzleImage:     slider.PuzzleImage,
		Width:           slider.Width,
		Height:          slider.Height,
		PuzzleSize:      slider.PuzzleSize,
		Y:               slider.Y,
	}, nil
}

func (s *CaptchaService) Verify(ctx context.Context, req *dto.CaptchaVerifyRequest) (*dto.CaptchaVerifyResponse, error) {
	raw, exists, err := s.redis.GetDel(ctx, captchaKeyPrefix+req.CaptchaID)
	if err != nil {
		return nil, err
	}
	if !exists || raw == "" {
		return nil, response.BadRequest("验证码已过期或不存在")
	}

	var stored storedCaptcha
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return nil, response.BadRequest("验证码已过期或不存在")
	}

	if math.Abs(*req.X-stored.X) > captchaTolerancePx {
		return nil, response.BadRequest("滑块验证失败，请重试")
	}

	if req.Duration != nil && (*req.Duration < minDragDurationMs || *req.Duration > maxDragDurationMs) {
		return nil, response.BadRequest("滑块验证失败，请重试")
	}

	if req.Trail != nil && len(*req.Trail) < minTrailPoints {
		return nil, response.BadRequest("滑块验证失败，请重试")
	}

	captchaToken, err := randomAlphaNum(32)
	if err != nil {
		return nil, err
	}

	if err := s.redis.Set(ctx, captchaTokenKeyPrefix+captchaToken, "1", captchaTokenTTL); err != nil {
		return nil, err
	}

	return &dto.CaptchaVerifyResponse{
		CaptchaToken: captchaToken,
	}, nil
}

func (s *CaptchaService) ConsumeCaptchaToken(ctx context.Context, captchaToken string) error {
	val, exists, err := s.redis.GetDel(ctx, captchaTokenKeyPrefix+captchaToken)
	if err != nil {
		return err
	}
	if !exists || val == "" {
		return response.BadRequest("验证码已失效，请重新验证")
	}
	return nil
}
