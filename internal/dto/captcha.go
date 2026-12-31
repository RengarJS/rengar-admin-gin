package dto

type CaptchaTrailPoint struct {
	X *float64 `json:"x" binding:"required"`
	Y *float64 `json:"y" binding:"required"`
	T *float64 `json:"t" binding:"required,gte=0"`
}

type CaptchaGenerateResponse struct {
	CaptchaID       string `json:"captchaId"`
	BackgroundImage string `json:"backgroundImage"`
	PuzzleImage     string `json:"puzzleImage"`
	Width           int    `json:"width"`
	Height          int    `json:"height"`
	PuzzleSize      int    `json:"puzzleSize"`
	Y               int    `json:"y"`
}

type CaptchaVerifyRequest struct {
	CaptchaID string               `json:"captchaId" binding:"required,min=1"`
	X         *float64             `json:"x" binding:"required"`
	Duration  *float64             `json:"duration" binding:"omitempty,gte=0"`
	Trail     *[]CaptchaTrailPoint `json:"trail" binding:"omitempty,max=500,dive"`
}

type CaptchaVerifyResponse struct {
	CaptchaToken string `json:"captchaToken"`
}
