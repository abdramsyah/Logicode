package repository

import (
	"database/sql"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"

	"github.com/labstack/echo/v4"
)

type IPaymentMethodRepository interface {
	FindPaymentMethods(ctx echo.Context, filter *dto.PaymentMethodFilter) (paymentMethods []model.PaymentMethod, err error)
	FindPaymentMethodByID(ctx echo.Context, ID uint) (paymentMethod *model.PaymentMethod, err error)
	CreatePaymentMethod(ctx echo.Context, paymentMethod *model.PaymentMethod) (err error)
	UpdatePaymentMethod(ctx echo.Context, ID uint, paymentMethod model.PaymentMethod) (err error)
	DeletePaymentMethod(ctx echo.Context, ID uint, userID uint) (err error)
	FindPaymentMethodByCode(ctx echo.Context, code string) (paymentMethod *model.PaymentMethod, err error)
}

type paymentMethodRepository struct {
	opt Option
}

func NewPaymentMethodRepository(opt Option) IPaymentMethodRepository {
	return &paymentMethodRepository{
		opt: opt,
	}
}

func (r *paymentMethodRepository) FindPaymentMethods(ctx echo.Context, filter *dto.PaymentMethodFilter) (paymentMethods []model.PaymentMethod, err error) {
	db := r.opt.DB
	if filter.Name != nil {
		db = db.Where("LOWER(payment_methods.name) like LOWER(?)", "%"+*filter.Name+"%")
	}
	if filter.Status != nil {
		db = db.Where("payment_methods.status = ?", *filter.Status)
	}
	err = db.
		Joins("UserCreate").
		Joins("UserUpdate").
		// Preload("ProviderMerchants", func(db *gorm.DB) *gorm.DB {
		// return db.Where("status = ?", constant.ProviderMerchantActive).Order("id ASC")
		// }).
		Order("id ASC").Find(&paymentMethods).Error
	return
}

func (r *paymentMethodRepository) FindPaymentMethodByID(ctx echo.Context, ID uint) (paymentMethod *model.PaymentMethod, err error) {
	paymentMethod = &model.PaymentMethod{}
	err = r.opt.DB.Preload("UserCreate").
		Preload("UserUpdate").First(paymentMethod, ID).Error
	return
}

func (r *paymentMethodRepository) CreatePaymentMethod(ctx echo.Context, paymentMethod *model.PaymentMethod) (err error) {
	err = r.opt.DB.Create(paymentMethod).Error
	return
}

func (r *paymentMethodRepository) UpdatePaymentMethod(ctx echo.Context, ID uint, paymentMethod model.PaymentMethod) (err error) {
	err = r.opt.DB.Where("id = ?", ID).Updates(paymentMethod).Error
	return
}

func (r *paymentMethodRepository) DeletePaymentMethod(ctx echo.Context, ID uint, userID uint) (err error) {
	paymentMethod := &model.PaymentMethod{}
	paymentMethod.ID = ID
	paymentMethod.DeletedBy = sql.NullInt64{
		Valid: true,
		Int64: int64(userID),
	}
	err = r.opt.DB.Delete(paymentMethod, ID).Error
	return
}

func (r *paymentMethodRepository) FindPaymentMethodByCode(ctx echo.Context, code string) (paymentMethod *model.PaymentMethod, err error) {
	paymentMethod = &model.PaymentMethod{}
	err = r.opt.DB.Where("code = ?", code).Preload("UserCreate").
		Preload("UserUpdate").First(paymentMethod).Error
	return
}
