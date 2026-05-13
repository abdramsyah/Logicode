package repository

import (
	"database/sql"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
)

type IProviderMerchantRepository interface {
	FindByID(ctx echo.Context, ID uint) (data *model.ProviderMerchants, err error)
	FindProviderMerchants(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProviderMerchantFilter) (providerMerchants []model.ProviderMerchants, err error)
	FindAllProviderMerchants(ctx echo.Context, filter *dto.ProviderMerchantFilter) (providerMerchants []model.ProviderMerchants, err error)
	CreateProviderMerchant(ctx echo.Context, providerMerchant *model.ProviderMerchants) (err error)
	UpdateProviderMerchant(ctx echo.Context, ID uint, providerMerchant model.ProviderMerchants) (err error)
	SetUndefaultProviderMerchant(ctx echo.Context, paymentMethodID uint) (err error)
	DeleteProviderMerchant(ctx echo.Context, ID uint, userID uint) (err error)
	CountProviderMerchants(ctx echo.Context, filter *dto.ProviderMerchantFilter) (count int64, err error)
}

type providerMerchantsRepository struct {
	opt Option
}

func NewProviderMerchantRepository(opt Option) IProviderMerchantRepository {
	return &providerMerchantsRepository{
		opt: opt,
	}
}

func (r *providerMerchantsRepository) FindByID(ctx echo.Context, ID uint) (data *model.ProviderMerchants, err error) {
	data = &model.ProviderMerchants{}
	err = r.opt.DB.
		// Joins("PaymentMethod").
		Joins("UserCreate").
		Joins("UserUpdate").First(data, ID).Error
	return
}

func (r *providerMerchantsRepository) FindAllProviderMerchants(ctx echo.Context, filter *dto.ProviderMerchantFilter) (ProviderMerchants []model.ProviderMerchants, err error) {
	db := r.opt.DB
	if filter.Name != nil {
		db = db.Where("LOWER(name) like LOWER(?)", "%"+*filter.Name+"%")
	}
	if filter.Status != nil {
		db = db.Where("provider_merchants.status = ?", *filter.Status)
	}
	err = db.Joins("UserCreate").
		Joins("UserUpdate").
		// Joins("PaymentMethod").
		Order("id ASC").Find(&ProviderMerchants).Error
	return
}

func (r *providerMerchantsRepository) FindProviderMerchants(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProviderMerchantFilter) (ProviderMerchants []model.ProviderMerchants, err error) {
	db := r.opt.DB
	if filter.Name != nil {
		db = db.Where("LOWER(name) like LOWER(?)", "%"+*filter.Name+"%")
	}
	if filter.Status != nil {
		db = db.Where("provider_merchants.status = ?", *filter.Status)
	}
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("UserCreate").
		Joins("UserUpdate").
		// Joins("PaymentMethod").
		Order("id ASC").Find(&ProviderMerchants).Error
	return
}

func (r *providerMerchantsRepository) CreateProviderMerchant(ctx echo.Context, providerMerchant *model.ProviderMerchants) (err error) {
	err = r.opt.DB.Create(providerMerchant).Error
	return
}

func (r *providerMerchantsRepository) UpdateProviderMerchant(ctx echo.Context, ID uint, providerMerchant model.ProviderMerchants) (err error) {
	err = r.opt.DB.Where("id = ?", ID).Updates(providerMerchant).Error
	return
}

func (r *providerMerchantsRepository) SetUndefaultProviderMerchant(ctx echo.Context, paymentMethodID uint) (err error) {
	err = r.opt.DB.Model(&model.ProviderMerchants{}).
		Where("is_default = ?", true).
		// Where("payment_method_id = ?", paymentMethodID).
		Update("is_default", false).Error
	return
}

func (r *providerMerchantsRepository) DeleteProviderMerchant(ctx echo.Context, ID uint, userID uint) (err error) {
	providerMerchant := &model.ProviderMerchants{}
	providerMerchant.ID = ID
	providerMerchant.DeletedBy = sql.NullInt64{
		Valid: true,
		Int64: int64(userID),
	}
	err = r.opt.DB.Delete(providerMerchant, ID).Error
	return
}

func (r *providerMerchantsRepository) CountProviderMerchants(ctx echo.Context, filter *dto.ProviderMerchantFilter) (count int64, err error) {
	db := r.opt.DB
	if filter.Name != nil {
		db = db.Where("LOWER(name) like LOWER(?)", "%"+*filter.Name+"%")
	}
	if filter.Status != nil {
		db = db.Where("provider_merchants.status = ?", *filter.Status)
	}
	err = db.Model(&model.ProviderMerchants{}).Count(&count).Error
	return
}
