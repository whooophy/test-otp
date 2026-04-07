package entities

import (
	"context"
	"errors"
	"time"
)

type OTPStatus string

const (
	OTPStatusCreated   OTPStatus = "created"
	OTPStatusValidated OTPStatus = "validated"
	OTPStatusExpired   OTPStatus = "expired"
)

var (
	ErrOTPNotFound        = errors.New("OTP not found")
	ErrOTPExpired         = errors.New("OTP expired")
	ErrOTPInvalid         = errors.New("OTP invalid")
	ErrOTPAlreadyVerified = errors.New("OTP already verified")
	ErrOTPStillActive     = errors.New("OTP still active")
)

type OTP struct {
	ID         string    `json:"id"`
	Identifier string    `json:"identifier"`
	OTPCode    string    `json:"otp_code"`
	Status     OTPStatus `json:"status"`
	Purpose    string    `json:"purpose"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
}

type SendOtpRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

type VerifyOtpRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Code   string `json:"code" binding:"required"`
}

type OTPRepository interface {
	Create(ctx context.Context, otp *OTP) error
	FindActive(ctx context.Context, userID, code string) (*OTP, error)
	UpdateStatus(ctx context.Context, id string, status OTPStatus) error
	ExpireOldOTP(ctx context.Context, userID string) error
}

type OTPUsecase interface {
	GenerateOTP(ctx context.Context, userID string) (string, error)
	VerifyOTP(ctx context.Context, userID, code string) (bool, error)
}
