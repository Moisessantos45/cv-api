package auth

import (
	"context"
	"cv_api/internal/models"
	"cv_api/internal/shared/utils"
	"fmt"

	"strings"
)

type UserBasic struct {
	ID    string `gorm:"column:id"`
	Email string `gorm:"column:email"`
}

type AuthRepository interface {
	Register(ctx context.Context, user *models.Auth) error
	GetByEmail(ctx context.Context, email string) (*models.Auth, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	CountUsers(ctx context.Context) (int64, error)
	GetActiveUserByEmail(ctx context.Context, email string) (*models.Auth, error)
	GetByID(ctx context.Context, userId uint64) (*models.Auth, error)
	GetBasicByID(ctx context.Context, userId uint64) (*UserBasic, error)
	GetBasicByEmail(ctx context.Context, email string) (*UserBasic, error)

	UpdateEmailConfirm(ctx context.Context, userId uint64) error
	UpdatePassword(ctx context.Context, userId uint64, newPassword string) error
	SetTwoFactor(ctx context.Context, userId uint64, enabled bool, secret string) error
}

type AuthService interface {
	Register(ctx context.Context, email string, password string) error
	Login(ctx context.Context, email string, password string) (*models.Auth, string, error)
	GetSession(ctx context.Context, userId uint64) (*models.Auth, error)
	RefreshToken(ctx context.Context, token string) (string, error)
	VerifyEmail(ctx context.Context, email string) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ForwardEmailVerification(ctx context.Context, email string) error
	ConfirmAccount(ctx context.Context, userId uint64, token string) error
	SendPasswordReset(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, userId uint64, newPassword string) error
	UpdatePassword(ctx context.Context, userId uint64, currentPassword string, newPassword string) error
	EnableTWOFA(ctx context.Context, userId uint64) (string, string, error)
	VerifyTOTP(ctx context.Context, userId uint64, code string) (bool, error)
	DisableTWOFA(ctx context.Context, userId uint64) error
	Verify2FALogin(ctx context.Context, sessionID string, code string) (*models.Auth, string, error)
	Logout(ctx context.Context, token string) error
}

func NewUser(email string, password string) (*models.Auth, error) {
	if email == "" || len(strings.TrimSpace(email)) <= 10 || !utils.EmailRegex.MatchString(email) {
		return nil, fmt.Errorf("email inválido: %s", email)
	}

	if password == "" || len(password) < 6 || len(password) > 24 {
		return nil, fmt.Errorf("la contraseña debe tener al menos 6 caracteres y no más de 24 caracteres")
	}

	return &models.Auth{
		Email:        email,
		PasswordHash: password,
	}, nil
}

func NewUserAdmin(email string, password string) (*models.Auth, error) {
	if email == "" || len(strings.TrimSpace(email)) <= 10 || !utils.EmailRegex.MatchString(email) {
		return nil, fmt.Errorf("email inválido: %s", email)
	}

	if password == "" || len(password) < 6 || len(password) > 24 {
		return nil, fmt.Errorf("la contraseña debe tener al menos 6 caracteres y no más de 24 caracteres")
	}

	return &models.Auth{
		Email:          email,
		PasswordHash:   password,
		FullProfile:    false,
		EmailConfirmed: false,
		FirstSession:   false,
	}, nil
}
