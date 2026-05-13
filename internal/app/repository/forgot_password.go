package repository

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"retail-pos-be/internal/app/model"
)

type IForgotPasswordRepository interface {
	Find(ctx echo.Context, condition *model.ForgotPassword) (ForgotPassword model.ForgotPassword, err error)
	Insert(ctx echo.Context, ForgotPassword *model.ForgotPassword, tx *gorm.DB) (err error)
	Update(ctx echo.Context, ForgotPassword model.ForgotPassword, conditions *model.ForgotPassword, tx *gorm.DB) (err error)
	Delete(ctx echo.Context, conditions *model.ForgotPassword, tx *gorm.DB) (err error)
}

type ForgotPasswordRepository struct {
	opt Option
}

func NewForgotPasswordRepository(opt Option) IForgotPasswordRepository {
	return &ForgotPasswordRepository{
		opt: opt,
	}
}

func (r *ForgotPasswordRepository) Find(ctx echo.Context, condition *model.ForgotPassword) (ForgotPassword model.ForgotPassword, err error) {
	err = r.opt.DB.Where(condition).First(&ForgotPassword).Error
	return
}

func (r *ForgotPasswordRepository) Insert(ctx echo.Context, ForgotPassword *model.ForgotPassword, tx *gorm.DB) (err error) {
	if tx != nil {
		err = tx.Create(ForgotPassword).Error
	} else {
		err = r.opt.DB.Create(ForgotPassword).Error
	}
	return
}

func (r *ForgotPasswordRepository) Update(ctx echo.Context, ForgotPassword model.ForgotPassword, conditions *model.ForgotPassword, tx *gorm.DB) (err error) {
	if tx != nil {
		err = tx.Where(conditions).Updates(ForgotPassword).Error
	} else {
		err = r.opt.DB.Where(conditions).Updates(ForgotPassword).Error
	}
	return
}

func (r *ForgotPasswordRepository) Delete(ctx echo.Context, conditions *model.ForgotPassword, tx *gorm.DB) (err error) {
	if tx != nil {
		err = tx.Where(conditions).Delete(&model.ForgotPassword{}).Error
	} else {
		err = r.opt.DB.Where(conditions).Delete(&model.ForgotPassword{}).Error
	}
	return
}
