package request

type RegisterRequest struct {
	Username     string  `json:"username" binding:"required,min=3,max=50"`
	Email        string  `json:"email" binding:"required,email,max=100"`
	PasswordHash string  `json:"password" binding:"required,min=6,max=100"`
	FullName     string  `json:"full_name" binding:"required,min=3,max=100"`
	PhoneNumber  *string `json:"phone_number" binding:"omitempty,min=10,max=20"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=100"`
	Password string `json:"password" binding:"required,min=6,max=100"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
