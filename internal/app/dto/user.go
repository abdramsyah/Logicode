package dto

import (
	"retail-pos-be/internal/app/constant"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

type UserAct struct {
	ID       uint   `json:"id"`
	FullName string `json:"full_name"`
	Status   string `json:"status"`
}

type UserFilter struct {
	IDs    []string `query:"ids"`
	Name   *string  `query:"name"`
	Email  *string  `query:"email"`
	Search *string  `query:"search"`
}

type CreateUserRequest struct {
	FullName    string `json:"full_name" tag:"Full Name"`
	Email       string `json:"email" tag:"Email"`
	Username    string `json:"username" tag:"Username"`
	RoleID      uint   `json:"role_id" tag:"Role"`
	StoreID     uint   `json:"store_id" tag:"User ID"`
	Password    string `json:"password" tag:"Password"`
	PhoneNumber string `json:"phone_number" tag:"Phone Number"`
	EmployeeID  string `json:"employee_id" tag:"Employee ID"`
}

func (r CreateUserRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.FullName,
			validation.Required, validation.Length(0, 100)),
		validation.Field(&r.Username,
			validation.Required, validation.Length(0, 100)),
		validation.Field(&r.RoleID,
			validation.Required),
		validation.Field(&r.Email,
			validation.Required,
			is.EmailFormat, validation.Length(0, 50)),
		validation.Field(&r.Password, validation.Required, validation.Length(0, 100)),
		validation.Field(&r.PhoneNumber, validation.Required, validation.Length(0, 15), is.Digit),
		validation.Field(&r.EmployeeID, validation.Required, validation.Length(0, 100)),
	)
}

type UserProfileResponse struct {
	ID          uint       `json:"id"`
	FullName    string     `json:"full_name"`
	Email       string     `json:"email"`
	Status      string     `json:"status"`
	Store       StoreEmbed `json:"store"`
	Role        RoleEmbed  `json:"role"`
	CreatedAt   string     `json:"created_at"`
	CreatedBy   UserAct    `json:"created_by"`
	UpdatedAt   string     `json:"updated_at"`
	UpdatedBy   UserAct    `json:"updated_by"`
	Username    string     `json:"username"`
	PhoneNumber string     `json:"phone_number"`
	EmployeeID  string     `json:"employee_id"`
}

type ChangePasswordRequest struct {
	OldPassword     string `json:"old_password" tag:"Old Password"`
	NewPassword     string `json:"new_password" tag:"New Password"`
	ConfirmPassword string `json:"confirm_password" tag:"Password Confirmation"`
}

func (r ChangePasswordRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.OldPassword,
			validation.Required, validation.Length(0, 100)),
		validation.Field(&r.NewPassword,
			validation.Required, validation.Length(0, 100)),
		validation.Field(&r.ConfirmPassword,
			validation.Required, validation.Length(0, 100)),
	)
}

type SetUserRoleRequest struct {
	RoleID uint `json:"role_id" tag:"Role ID"`
}

func (r SetUserRoleRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.RoleID,
			validation.Required),
	)
}

type UpdateUserRequest struct {
	FullName    string `json:"full_name" tag:"Full Name"`
	Email       string `json:"email" tag:"Email"`
	Status      string `json:"status" tag:"Status"`
	RoleID      uint   `json:"role_id" tag:"Role"`
	StoreID     uint   `json:"store_id" tag:"User ID"`
	PhoneNumber string `json:"phone_number" tag:"Phone Number"`
	EmployeeID  string `json:"employee_id" tag:"Employee ID"`
}

func (r UpdateUserRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.FullName,
			validation.Required, validation.Length(0, 100)),
		validation.Field(&r.Email,
			validation.Required,
			is.EmailFormat, validation.Length(0, 50)),
		validation.Field(&r.Status,
			validation.Required, validation.In(constant.UserStatusActive, constant.UserStatusInactive)),
		validation.Field(&r.RoleID,
			validation.Required),
		validation.Field(&r.PhoneNumber,
			validation.Required, validation.Length(0, 15), is.Digit),
		validation.Field(&r.EmployeeID,
			validation.Required, validation.Length(0, 100)),
	)
}

type UserOrder struct {
	ID         uint   `json:"id"`
	FullName   string `json:"full_name"`
	Status     string `json:"status"`
	EmployeeID string `json:"employee_id"`
	RoleName   string `json:"role_name"`
}

type UpdateProfileRequest struct {
	FullName    string `json:"full_name" tag:"Full Name"`
	Email       string `json:"email" tag:"Email"`
	PhoneNumber string `json:"phone_number" tag:"Phone Number"`
}

func (r UpdateProfileRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.FullName,
			validation.Required, validation.Length(0, 100)),
		validation.Field(&r.Email,
			validation.Required,
			is.EmailFormat, validation.Length(0, 50)),
		validation.Field(&r.PhoneNumber,
			validation.Required, validation.Length(0, 15), is.Digit),
	)
}
