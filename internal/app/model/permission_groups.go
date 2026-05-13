package model

import (
	"database/sql"
	"gorm.io/gorm"
)

type PermissionGroup struct {
	gorm.Model
	Name        string
	Description sql.NullString
	Permissions []Permission
}
