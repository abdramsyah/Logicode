package dto

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type OTPRequestRequest struct {
	UserID string `json:"user_id" tag:"User ID"`
}

func (r OTPRequestRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.UserID,
			validation.Required),
	)
}

type OTPRequestResponse struct {
	UserID string `json:"user_id"`
	OTP    string `json:"otp"`
}

type OTPValidateRequest struct {
	UserID string `json:"user_id" tag:"User ID"`
	OTP    string `json:"otp" tag:"OTP"`
}

func (r OTPValidateRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.UserID,
			validation.Required),
		validation.Field(&r.OTP,
			validation.Required,
			validation.Match(regexp.MustCompile(`^\d{5,6}$`))),
	)
}

type OTPValidateResponse struct {
	UserID  string `json:"user_id"`
	Message string `json:"message"`
}
