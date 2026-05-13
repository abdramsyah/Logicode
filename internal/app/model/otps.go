package model

import "time"

type OTP struct {
	ID          uint `gorm:"primaryKey"`
	UserID      string
	OTPCode     string
	Status      string
	ExpiredAt   time.Time
	ValidatedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (a *OTP) TableName() string {
	return "otps"
}
