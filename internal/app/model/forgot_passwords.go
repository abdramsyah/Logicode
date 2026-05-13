package model

import (
	"time"
)

type ForgotPassword struct {
	Email     string
	Token     string
	Counter   int
	CreatedAt time.Time
}
