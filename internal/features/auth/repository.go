package auth

import (
	"context"
	"cv_api/internal/models"
	"cv_api/internal/shared/errorsx"
	"cv_api/internal/shared/helper"
	"log"

	"gorm.io/gorm"
)

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) AuthRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Register(ctx context.Context, user *models.Auth) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(user).Error)
}

func (r *PostgresRepository) GetByEmail(ctx context.Context, email string) (*models.Auth, error) {
	var user models.Auth
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error

	if err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *PostgresRepository) GetBasicByID(ctx context.Context, id uint64) (*UserBasic, error) {
	var user UserBasic
	err := r.db.WithContext(ctx).Model(&models.Auth{}).Where("id = ?", id).Take(&user).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *PostgresRepository) GetBasicByEmail(ctx context.Context, email string) (*UserBasic, error) {
	var user UserBasic
	err := r.db.WithContext(ctx).Model(&models.Auth{}).Where("email = ?", email).Take(&user).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *PostgresRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Auth{}).Where("email = ?", email).Count(&count).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}

	return count > 0, nil
}

func (r *PostgresRepository) CountUsers(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Auth{}).Count(&count).Error
	if err != nil {
		return 0, helper.TranslateDBError(err)
	}
	return count, nil
}

func (r *PostgresRepository) GetActiveUserByEmail(ctx context.Context, email string) (*models.Auth, error) {
	var user models.Auth
	err := r.db.WithContext(ctx).
		Where("email = ?", email).First(&user).Error

	if err != nil {
		return nil, helper.TranslateDBError(err)
	}

	if !user.EmailConfirmed {
		log.Printf("Intento de inicio de sesión con email no verificado: %s", email)
		return nil, errorsx.ErrCodeEmailNotVerified
	}

	return &user, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, userId uint64) (*models.Auth, error) {
	var user models.Auth
	err := r.db.WithContext(ctx).Where("id = ?", userId).First(&user).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *PostgresRepository) UpdateEmailConfirm(ctx context.Context, userId uint64) error {
	return helper.TranslateDBError(
		r.db.WithContext(ctx).Model(&models.Auth{}).Where("id = ?", userId).Update("email_confirmed", true).Error,
	)
}

func (r *PostgresRepository) UpdatePassword(ctx context.Context, userId uint64, newPassword string) error {
	return helper.TranslateDBError(
		r.db.WithContext(ctx).Model(&models.Auth{}).Where("id = ?", userId).Update("password_hash", newPassword).Error,
	)
}

func (r *PostgresRepository) SetTwoFactor(ctx context.Context, userId uint64, enabled bool, secret string) error {
	updates := map[string]any{
		"two_factor_enabled": enabled,
		"two_factor_secret":  "",
	}

	if enabled {
		updates["two_factor_secret"] = secret
	}

	return helper.TranslateDBError(
		r.db.WithContext(ctx).Model(&models.Auth{}).
			Where("id = ?", userId).
			Updates(updates).Error,
	)
}
