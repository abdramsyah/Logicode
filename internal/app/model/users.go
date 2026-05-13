package model

import (
	"database/sql"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	FullName     string
	Email        string
	PasswordHash string
	RoleID       uint
	Status       string
	StoreID      sql.NullInt64
	CreatedBy    uint
	UpdatedBy    uint
	DeletedBy    sql.NullInt64
	UserCreate   *User `gorm:"foreignKey:CreatedBy"`
	UserUpdate   *User `gorm:"foreignKey:UpdatedBy"`
	UserDelete   *User `gorm:"foreignKey:DeletedBy"`
	Role         *Role
	Store        *Store
	Username     string
	PhoneNumber  string
	EmployeeID   string
}

// TableName sets the insert table name for this struct type
func (a *User) TableName() string {
	return "users"
}
