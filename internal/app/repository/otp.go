package repository

import (
	"time"

	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/model"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type IOTPRepository interface {
	FindLatestByUserID(ctx echo.Context, userID string) (otp model.OTP, err error)
	InvalidateActiveByUserID(ctx echo.Context, userID string, now time.Time, tx *gorm.DB) (err error)
	Insert(ctx echo.Context, otp *model.OTP, tx *gorm.DB) (err error)
	UpdateStatus(ctx echo.Context, id uint, status string, validatedAt *time.Time, tx *gorm.DB) (err error)
}

type otpRepository struct {
	opt Option
}

func NewOTPRepository(opt Option) IOTPRepository {
	return &otpRepository{opt: opt}
}

func (r *otpRepository) FindLatestByUserID(ctx echo.Context, userID string) (otp model.OTP, err error) {
	err = r.opt.DB.WithContext(ctx.Request().Context()).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		First(&otp).Error
	return
}

func (r *otpRepository) InvalidateActiveByUserID(ctx echo.Context, userID string, now time.Time, tx *gorm.DB) (err error) {
	db := r.opt.DB
	if tx != nil {
		db = tx
	}

	err = db.WithContext(ctx.Request().Context()).
		Model(&model.OTP{}).
		Where("user_id = ? AND status = ? AND expired_at > ?", userID, constant.OTPStatusCreated, now).
		Updates(map[string]interface{}{
			"status":     constant.OTPStatusExpired,
			"updated_at": now,
		}).Error
	return
}

func (r *otpRepository) Insert(ctx echo.Context, otp *model.OTP, tx *gorm.DB) (err error) {
	db := r.opt.DB
	if tx != nil {
		db = tx
	}

	err = db.WithContext(ctx.Request().Context()).Create(otp).Error
	return
}

func (r *otpRepository) UpdateStatus(ctx echo.Context, id uint, status string, validatedAt *time.Time, tx *gorm.DB) (err error) {
	db := r.opt.DB
	if tx != nil {
		db = tx
	}

	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}
	if validatedAt != nil {
		updates["validated_at"] = *validatedAt
	}

	err = db.WithContext(ctx.Request().Context()).Model(&model.OTP{}).
		Where("id = ?", id).
		Updates(updates).Error
	return
}
