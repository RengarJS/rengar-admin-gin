package dto

type AuthPublicKeyResponse struct {
	PublicKey string `json:"publicKey"`
}

type AuthLoginRequest struct {
	Username     string `json:"username" binding:"required,min=3,max=20"`
	Password     string `json:"password" binding:"required,min=1,max=2048"`
	CaptchaToken string `json:"captchaToken" binding:"required,min=1"`
}

type AuthLoginResponse struct {
	Token string `json:"token"`
}

type AuthDetailResponse struct {
	ID       int      `json:"id"`
	Username string   `json:"username"`
	Codes    []string `json:"codes"`
}

type AuthPasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required,min=1,max=2048"`
	NewPassword string `json:"newPassword" binding:"required,min=1,max=2048"`
}
