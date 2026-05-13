package repository

import (
	"gorm.io/gorm"
	"retail-pos-be/internal/app/model"

	"github.com/labstack/echo/v4"
)

type IQrisPaymentRepository interface {
	CreateQrisPayment(ctx echo.Context, data *model.QrisPayment) (err error)
	FindByID(ctx echo.Context, ID string) (data *model.QrisPayment, err error)
	UpdateQrisPayment(ctx echo.Context, data *model.QrisPayment, tx *gorm.DB) (err error)
}

type qrisPaymentRepository struct {
	opt Option
}

func NewQrisPaymentRepository(opt Option) IQrisPaymentRepository {
	return &qrisPaymentRepository{
		opt: opt,
	}
}
func (r *qrisPaymentRepository) CreateQrisPayment(ctx echo.Context, data *model.QrisPayment) (err error) {
	err = r.opt.DB.Create(data).Error
	return
}
func (r *qrisPaymentRepository) FindByID(ctx echo.Context, ID string) (data *model.QrisPayment, err error) {
	data = &model.QrisPayment{}
	err = r.opt.DB.Where("id = ?", ID).First(data).Error
	return
}
func (r *qrisPaymentRepository) UpdateQrisPayment(ctx echo.Context, data *model.QrisPayment, tx *gorm.DB) (err error) {
	err = tx.Where("id = ?", data.ID).
		Updates(data).Error
	return
}
