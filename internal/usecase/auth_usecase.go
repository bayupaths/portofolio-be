package usecase

import (
	"time"

	"github.com/bayupaths/portofolio-be/domain/auth"
	"github.com/bayupaths/portofolio-be/domain/user"
	"github.com/bayupaths/portofolio-be/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

type authUseCase struct {
	userRepo         user.Repository
	refreshTokenRepo auth.RefreshTokenRepository
	JwtManager       *jwt.JWTManager
	accessTokenTTL   time.Duration
	refreshTokenTTL  time.Duration
}

func NewAuthUseCase(
	userRepo user.Repository,
	refreshTokenRepo auth.RefreshTokenRepository,
	jwtManager *jwt.JWTManager,
	accessTokenTTL time.Duration,
	refreshTokenTTL time.Duration,
) auth.Service {
	return &authUseCase{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		JwtManager:       jwtManager,
		accessTokenTTL:   accessTokenTTL,
		refreshTokenTTL:  refreshTokenTTL,
	}
}

func (uc *authUseCase) Register(req *auth.RegisterRequest) (*auth.AuthResponse, error) {
	// Check if email exists
	exists, err := uc.userRepo.ExistsByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, auth.ErrEmailAlreadyExists
	}

	// Check if username exists
	exists, err = uc.userRepo.ExistsByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, auth.ErrUsernameAlreadyExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	// Create user
	newUser := &user.User{
		ID:           uuid.New().String(),
		Username:     req.Username,
		Email:        req.Email,
		FullName:     req.FullName,
		PasswordHash: string(hashedPassword),
		IsActive:     true,
		IsVerified:   false,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := uc.userRepo.Create(newUser); err != nil {
		return nil, err
	}

	// Generate tokens
	return uc.generateAuthResponse(newUser)
}
