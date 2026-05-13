package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

// SupplierFilter untuk filter pencarian berdasarkan name
type SupplierFilter struct {
	Kode  *string `query:"kode"`
	Name  *string `query:"name"`
	Email *string `query:"email"`
}

// CreateUpdateSupplierRequest represents the data transfer object for creating or updating a supplier.
type CreateUpdateSupplierRequest struct {
	ID           int64   `json:"id,omitempty"`             // ID of the supplier (for updates)
	Kode         string  `json:"code" validate:"required"` // Unique code for the supplier
	Name         string  `json:"name" validate:"required"` // Name of the supplier
	Alamat       string  `json:"alamat"`                   // Address of the supplier
	Alamat2      string  `json:"alamat2"`                  // Additional address
	Kota         string  `json:"kota"`                     // City
	Telp         string  `json:"telp"`                     // Telephone number
	Fax          string  `json:"fax"`                      // Telephone number
	Email        string  `json:"email" validate:"email"`   // Email address
	NoNPWP       string  `json:"no_npwp"`
	SaldoDeposit float64 `json:"saldo_deposit"`        // Deposit balance
	CreatedAt    string  `json:"created_at,omitempty"` // Creation timestamp
	CreatedBy    int64   `json:"created_by,omitempty"` // User ID who created the record
	UpdatedAt    string  `json:"updated_at,omitempty"` // Update timestamp
	UpdatedBy    int64   `json:"updated_by,omitempty"` // User ID who updated the record
	DeletedAt    string  `json:"deleted_at,omitempty"` // Deletion timestamp (soft delete)
	DeletedBy    int64   `json:"deleted_by,omitempty"` // User ID who deleted the record
}

// Validate validates the CreateUpdateSupplierRequest fields.
func (r CreateUpdateSupplierRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Kode, validation.Required),
		validation.Field(&r.Name, validation.Required),
		validation.Field(&r.Email, validation.Required, is.Email), // Email validation if required
	)
}

// SupplierResponse untuk response data member
type SupplierResponse struct {
	ID           uint    `json:"id,omitempty,omitempty"`             // ID of the supplier (for updates)
	Code         string  `json:"kode,omitempty" validate:"required"` // Unique code for the supplier
	Name         string  `json:"name,omitempty" validate:"required"` // Name of the supplier
	Alamat       string  `json:"alamat,omitempty"`                   // Address of the supplier
	SaldoPiutang float64 `json:"saldo_piutang,omitempty"`            // Receivable balance
	TglSaldo     string  `json:"tgl_saldo,omitempty"`                // Date of balance
	Nomor        string  `json:"nomor,omitempty"`                    // Supplier number
	Telp         string  `json:"telp,omitempty"`                     // Telephone number
	Fax          string  `json:"fax,omitempty"`                      // Fax number
	Email        string  `json:"email,omitempty" validate:"email"`   // Email address
	NoNPWP       string  `json:"no_npwp,omitempty"`                  // Tax identification number
	Tampil       bool    `json:"tampil,omitempty"`                   // Display status
	Kota         string  `json:"kota,omitempty"`                     // City
	Alamat2      string  `json:"alamat2,omitempty"`                  // Additional address
	Contact      string  `json:"contact,omitempty"`                  // Contact person
	SaldoDeposit float64 `json:"saldo_deposit,omitempty"`            // Deposit balance
	CreatedAt    string  `json:"created_at,omitempty"`
	CreatedBy    UserAct `json:"created_by,omitempty"`
	UpdatedAt    string  `json:"updated_at,omitempty"`
	UpdatedBy    UserAct `json:"updated_by,omitempty"`
}

// MemberEmbed untuk embed data member yang lebih ringkas
type MemberEmbed struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
