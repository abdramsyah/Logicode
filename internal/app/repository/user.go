package repository

import (
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type IUserRepository interface {
	Count(ctx echo.Context, filter *dto.UserFilter) (count int64, err error)
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.UserFilter) (users []model.User, err error)
	FindByEmail(ctx echo.Context, email string) (user model.User, err error)
	FindByUsername(ctx echo.Context, username string) (user model.User, err error)
	FindByEmployeeID(ctx echo.Context, employeeID string) (user model.User, err error)
	FindByID(ctx echo.Context, userID uint) (user model.User, err error)
	Update(ctx echo.Context, user model.User, conditions *model.User, tx *gorm.DB) (err error)
	UpdateWithMap(ctx echo.Context, userID uint, user map[string]interface{}) (err error)
	Create(ctx echo.Context, user *model.User, tx *gorm.DB) (err error)
	FindAll(ctx echo.Context, filter *dto.UserFilter) (users []model.User, err error)
	FindLastCodePurchase(ctx echo.Context) (purchase *model.Orders, err error)
}

type userRepository struct {
	opt Option
}

func NewUserRepository(opt Option) IUserRepository {
	return &userRepository{
		opt: opt,
	}
}

func (r *userRepository) generateCondition(db *gorm.DB, filter *dto.UserFilter) *gorm.DB {
	if filter.Name != nil {
		db = db.Where("LOWER(full_name) like LOWER(?)", *filter.Name+"%")
	}
	if filter.Email != nil {
		db = db.Where("LOWER(email) like LOWER(?)", *filter.Email+"%")
	}
	if len(filter.IDs) > 0 {
		db = db.Where("id = ANY(?)", pq.Array(filter.IDs))
	}
	if filter.Search != nil {
		db = db.Where("(LOWER(full_name) like LOWER(?) OR LOWER(email) like LOWER(?))", *filter.Search+"%", *filter.Search+"%")
	}

	return db
}

func (r *userRepository) Count(ctx echo.Context, filter *dto.UserFilter) (count int64, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = r.opt.DB.Model(&model.User{}).Count(&count).Error
	return
}

func (r *userRepository) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.UserFilter) (users []model.User, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("Role").
		// Joins("UserCreate").
		// Joins("UserUpdate").
		Joins("Store").
		Order("id DESC").Find(&users).Error
	return
}

func (r *userRepository) FindByEmail(ctx echo.Context, email string) (user model.User, err error) {
	err = r.opt.DB.Joins("Role").First(&user, "email = ?", email).Error
	return
}

func (r *userRepository) FindByUsername(ctx echo.Context, username string) (user model.User, err error) {
	err = r.opt.DB.Debug().Joins("Role").First(&user, "username = ?", username).Error
	return
}

func (r *userRepository) FindByEmployeeID(ctx echo.Context, employeeID string) (user model.User, err error) {
	err = r.opt.DB.Joins("Role").First(&user, "employee_id = ?", employeeID).Error
	return
}

func (r *userRepository) FindByID(ctx echo.Context, userID uint) (user model.User, err error) {
	err = r.opt.DB.
		Joins("Role").
		Joins("UserCreate").
		Joins("UserUpdate").
		Joins("Store").First(&user, userID).Error
	return
}

func (r *userRepository) Update(ctx echo.Context, user model.User, conditions *model.User, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	err = executor.Where(conditions).Updates(user).Error
	return
}

func (r *userRepository) Create(ctx echo.Context, user *model.User, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	err = executor.Create(user).Error
	return
}

func (r *userRepository) UpdateWithMap(ctx echo.Context, userID uint, user map[string]interface{}) (err error) {
	err = r.opt.DB.Model(&model.User{}).Where("id = ?", userID).Updates(user).Error
	return
}

func (r *userRepository) FindAll(ctx echo.Context, filter *dto.UserFilter) (users []model.User, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.
		Joins("Role").
		Joins("UserCreate").
		Joins("UserUpdate").
		Joins("Store").
		Order("id DESC").Find(&users).Error
	return
}

func (r *userRepository) FindLastCodePurchase(ctx echo.Context) (order *model.Orders, err error) {
	order = &model.Orders{}
	err = r.opt.DB.
		Select("code").   // Mengambil kolom 'code' saja
		Order("id DESC"). // Urutkan berdasarkan 'id' secara descending
		Limit(1).         // Ambil hanya satu data terakhir
		First(&order).    // Ambil data pertama setelah diurutkan
		Error
	return
}
