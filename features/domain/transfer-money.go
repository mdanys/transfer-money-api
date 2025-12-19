package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	UserID      uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	FirstName   string
	LastName    string
	PhoneNumber string `gorm:"uniqueIndex"`
	Address     string
	PIN         string
	Balance     float64 `gorm:"default:0"`
	CreatedDate string
	UpdatedDate string
}

type RefreshToken struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	Token     string    `gorm:"type:text;uniqueIndex;not null"`
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type UpdateProfileRequest struct {
	FirstName string `json:"first_name" form:"first_name"`
	LastName  string `json:"last_name" form:"last_name"`
	Address   string `json:"address" form:"address"`
}

type UpdateProfileResponse struct {
	UserID      string `json:"user_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Address     string `json:"address"`
	UpdatedDate string `json:"updated_date"`
}

type UserRequest struct {
	FirstName   string `json:"first_name" form:"first_name"`
	LastName    string `json:"last_name" form:"last_name"`
	PhoneNumber string `json:"phone_number" form:"phone_number"`
	Address     string `json:"address" form:"address"`
	PIN         string `json:"pin" form:"pin"`
}

type UserCreateResponse struct {
	UserID      string `json:"user_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	PhoneNumber string `json:"phone_number"`
	Address     string `json:"address"`
	CreatedDate string `json:"created_date"`
}

type UserLoginRequest struct {
	PhoneNumber string `json:"phone_number" form:"phone_number"`
	PIN         string `json:"pin" form:"pin"`
}

type UserLoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" form:"refresh_token"`
}

type TopUpRequestOnly struct {
	Amount float64 `json:"amount" form:"amount"`
}

type TopUpRequest struct {
	TransactionType string  `json:"transaction_type" form:"transaction_type"`
	Amount          float64 `json:"amount" form:"amount" validate:"required,gt=0"`
	Remarks         string  `json:"remarks" form:"remarks"`
	BalanceBefore   float64 `json:"balance_before" form:"balance_before"`
	BalanceAfter    float64 `json:"balance_after" form:"balance_after"`
}

type TopUp struct {
	TopUpID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Status          string    `gorm:"type:text;not null"`
	UserID          uuid.UUID `gorm:"type:uuid;not null;index"`
	TransactionType string    `gorm:"type:text;not null"`
	Amount          float64   `gorm:"not null"`
	Remarks         string    `gorm:"type:text"`
	BalanceBefore   float64   `gorm:"not null"`
	BalanceAfter    float64   `gorm:"not null"`
	CreatedDate     string    `gorm:"not null"`
}

type TopUpResponse struct {
	TopUpID       string  `json:"top_up_id"`
	AmountTopUp   float64 `json:"amount_top_up"`
	BalanceBefore float64 `json:"balance_before"`
	BalanceAfter  float64 `json:"balance_after"`
	CreatedDate   string  `json:"created_date"`
}

type Payment struct {
	PaymentID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Status          string    `gorm:"type:text;not null"`
	UserID          uuid.UUID `gorm:"type:uuid;not null;index"`
	TransactionType string    `gorm:"type:text;not null"`
	Amount          float64   `gorm:"not null"`
	Remarks         string    `gorm:"type:text"`
	BalanceBefore   float64   `gorm:"not null"`
	BalanceAfter    float64   `gorm:"not null"`
	CreatedDate     string    `gorm:"not null"`
}

type PaymentRequestOnly struct {
	Amount  float64 `json:"amount" form:"amount"`
	Remarks string  `json:"remarks" form:"remarks"`
}

type PaymentRequest struct {
	TransactionType string  `json:"transaction_type" form:"transaction_type"`
	Amount          float64 `json:"amount" form:"amount" validate:"required,gt=0"`
	Remarks         string  `json:"remarks" form:"remarks" validate:"required"`
	BalanceBefore   float64 `json:"balance_before" form:"balance_before"`
	BalanceAfter    float64 `json:"balance_after" form:"balance_after"`
}

type PaymentResponse struct {
	PaymentID     string  `json:"payment_id"`
	Amount        float64 `json:"amount"`
	Remarks       string  `json:"remarks"`
	BalanceBefore float64 `json:"balance_before"`
	BalanceAfter  float64 `json:"balance_after"`
	CreatedDate   string  `json:"created_date"`
}

type Transfer struct {
	TransferID      uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Status          string    `gorm:"type:text;not null"`
	UserID          uuid.UUID `gorm:"type:uuid;not null;index"`
	TransactionType string    `gorm:"type:text;not null"`
	Amount          float64   `gorm:"not null"`
	Remarks         string    `gorm:"type:text"`
	BalanceBefore   float64   `gorm:"not null"`
	BalanceAfter    float64   `gorm:"not null"`
	CreatedDate     string    `gorm:"not null"`
}

type TransferRequestOnly struct {
	TargetUser string  `json:"target_user" form:"target_user"`
	Amount     float64 `json:"amount" form:"amount"`
	Remarks    string  `json:"remarks" form:"remarks"`
}

type TransferRequest struct {
	TargetUser      string  `json:"target_user" form:"target_user" validate:"required,uuid4"`
	TransactionType string  `json:"transaction_type" form:"transaction_type"`
	Amount          float64 `json:"amount" form:"amount" validate:"required,gt=0"`
	Remarks         string  `json:"remarks" form:"remarks" validate:"required"`
	BalanceBefore   float64 `json:"balance_before" form:"balance_before"`
	BalanceAfter    float64 `json:"balance_after" form:"balance_after"`
}

type TransferResponse struct {
	TransferID    string  `json:"transfer_id"`
	Amount        float64 `json:"amount"`
	Remarks       string  `json:"remarks"`
	BalanceBefore float64 `json:"balance_before"`
	BalanceAfter  float64 `json:"balance_after"`
	CreatedDate   string  `json:"created_date"`
}

type TransactionHistory struct {
	TransferID      string  `json:"transfer_id,omitempty"`
	PaymentID       string  `json:"payment_id,omitempty"`
	TopUpID         string  `json:"top_up_id,omitempty"`
	Status          string  `json:"status"`
	UserID          string  `json:"user_id"`
	TransactionType string  `json:"transaction_type"`
	Amount          float64 `json:"amount"`
	Remarks         string  `json:"remarks"`
	BalanceBefore   float64 `json:"balance_before"`
	BalanceAfter    float64 `json:"balance_after"`
	CreatedDate     string  `json:"created_date"`
}
