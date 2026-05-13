package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

type LoginRequest struct {
	Username string `json:"username" tag:"Username"`
	Password string `json:"password" tag:"Password"`
}

func (r LoginRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Username,
			validation.Required),
		validation.Field(&r.Password,
			validation.Required),
	)
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" tag:"Refresh Token"`
}

func (r RefreshTokenRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.RefreshToken,
			validation.Required),
	)
}

type JwtToken struct {
	AccessToken         string `json:"accessToken"`
	AccessTokenExpires  int64  `json:"accessTokenExpires"`
	RefreshToken        string `json:"refreshToken"`
	RefreshTokenExpires int64  `json:"refreshTokenExpires"`
}

type TokenValidationResult struct {
	UserID     uint
	AccessUUID string
	RoleType   string
}

type ForgotPasswordProcessRequest struct {
	Email           string `json:"email" tag:"Email"`
	Token           string `json:"token" tag:"Token"`
	Password        string `json:"password" tag:"Password"`
	ConfirmPassword string `json:"confirm_password" tag:"Password Confirmation"`
}

func (r ForgotPasswordProcessRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Email,
			validation.Required,
			is.Email),
		validation.Field(&r.Token,
			validation.Required),
		validation.Field(&r.Password,
			validation.Required),
		validation.Field(&r.ConfirmPassword,
			validation.Required),
	)
}

type ForgotPasswordCheckTokenRequest struct {
	Email string `json:"email" tag:"Email"`
	Token string `json:"token" tag:"Token"`
}

func (r ForgotPasswordCheckTokenRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Email,
			validation.Required,
			is.Email),
		validation.Field(&r.Token,
			validation.Required),
	)
}

type PasswordResetRequest struct {
	Email string `json:"email" tag:"Email"`
}

func (r PasswordResetRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Email,
			validation.Required,
			is.Email),
	)
}
