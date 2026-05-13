package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// BranchFilter untuk filter pencarian berdasarkan nama dan status
type BranchFilter struct {
	Name   *string `query:"name"`
	Status *string `query:"status"`
}

// CreateUpdateBranchRequest untuk request pembuatan atau pembaruan data branch
type CreateUpdateBranchRequest struct {
	Code           string  `json:"code" tag:"Code"`
	Name           string  `json:"name" tag:"Name"`
	Address        *string `json:"address" tag:"Address"`
	MaxDebt        float64 `json:"max_debt" tag:"Max Debt"`
	DebtBalance    float64 `json:"debt_balance" tag:"Debt Balance"`
	NonTaxpayer    *string `json:"non_taxpayer" tag:"Non Taxpayer"`
	TaxpayerStatus *string `json:"taxpayer_status" tag:"Taxpayer Status"`
	Link           *string `json:"link" tag:"Link"`
	Status         string  `json:"status" tag:"Status"`
}

// Validate untuk validasi data CreateUpdateBranchRequest
func (r CreateUpdateBranchRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Code, validation.Required),
		validation.Field(&r.Name, validation.Required),
		validation.Field(&r.Status,
			validation.Required, validation.In("Active", "Inactive")),
	)
}

// BranchResponse untuk response data branch
type BranchResponse struct {
	ID             uint    `json:"id"`
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	Address        string  `json:"address"`
	MaxDebt        float64 `json:"max_debt"`
	DebtBalance    float64 `json:"debt_balance"`
	NonTaxpayer    *string `json:"non_taxpayer"`
	TaxpayerStatus *string `json:"taxpayer_status"`
	Link           *string `json:"link"`
	Status         string  `json:"status"`
	CreatedAt      string  `json:"created_at"`
	CreatedBy      UserAct `json:"created_by"`
	UpdatedAt      string  `json:"updated_at"`
	UpdatedBy      UserAct `json:"updated_by"`
}

// BranchEmbed untuk embed data branch yang lebih ringkas
type BranchEmbed struct {
	ID   uint   `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}
