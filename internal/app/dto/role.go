package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type CreateUpdateRoleRequest struct {
	Name        string  `json:"name" tag:"Name"`
	Description *string `json:"description" tag:"Decription"`
}

func (r CreateUpdateRoleRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Name,
			validation.Required),
	)
}

type RolePermissions struct {
	PermissionGroupID int `json:"permission_group_id" tag:"Permission Group ID"`
	PermissionID      int `json:"permission_id" tag:"Permission ID"`
}

func (r RolePermissions) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.PermissionGroupID,
			validation.Required),
		validation.Field(&r.PermissionID,
			validation.Required),
	)
}

type UpdateRolePermissionsRequest struct {
	Permissions []RolePermissions `json:"role_permissions" tag:"Role Permissions"`
}

//func (r UpdateRolePermissionsRequest) Validate() error {
//	validation.ErrorTag = "tag"
//	return validation.ValidateStruct(&r,
//		validation.Field(&r.Permissions,
//			validation.Required),
//	)
//}

type RoleResponse struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	RoleType    string  `json:"role_type"`
	CreatedAt   string  `json:"created_at"`
	CreatedBy   UserAct `json:"created_by"`
	UpdatedAt   string  `json:"updated_at"`
	UpdatedBy   UserAct `json:"updated_by"`
}

type RoleEmbed struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	RoleType string `json:"role_type"`
}

type RoleFilter struct {
	Name *string `query:"name"`
}
