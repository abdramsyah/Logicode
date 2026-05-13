package model

import (
	"database/sql"
	"gorm.io/gorm"
)

type Permission struct {
	gorm.Model
	PermissionGroupID uint
	Name              string
	Description       sql.NullString
	PermissionGroup   PermissionGroup
}
