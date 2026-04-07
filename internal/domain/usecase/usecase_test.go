package usecase

import (
	"context"
	"testing"

	"github.com/arifkurniawan200/test/otp/cmd/config"
	"github.com/arifkurniawan200/test/otp/internal/domain/entities"
	"github.com/arifkurniawan200/test/otp/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestOTPUsecase_GenerateOTP(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{
		OTP: config.OTPConfig{
			CodeLength:     6,
			TimeoutMinutes: 2,
		},
	}

	t.Run("success generate otp", func(t *testing.T) {
		repo := mocks.NewOTPRepository(t)
		uc := NewOTPUsecase(repo, cfg)
		identifier := "arifkurniawan"
		repo.EXPECT().FindActive(ctx, identifier, "").Return(nil, nil)
		repo.EXPECT().Create(ctx, mock.AnythingOfType("*entities.OTP")).Return(nil)
		code, err := uc.GenerateOTP(ctx, identifier)
		assert.NoError(t, err)
		assert.Len(t, code, 6)
	})

	t.Run("failed when otp still active", func(t *testing.T) {
		repo := mocks.NewOTPRepository(t)
		uc := NewOTPUsecase(repo, cfg)
		identifier := "user@example.com"
		existingOTP := &entities.OTP{ID: "123", Identifier: identifier}
		repo.EXPECT().FindActive(ctx, identifier, "").Return(existingOTP, nil)
		code, err := uc.GenerateOTP(ctx, identifier)
		assert.Error(t, err)
		assert.Equal(t, "", code)
		assert.Contains(t, err.Error(), entities.ErrOTPStillActive.Error())
	})
}

func TestOTPUsecase_VerifyOTP(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{}

	t.Run("success verify otp", func(t *testing.T) {
		repo := mocks.NewOTPRepository(t)
		uc := NewOTPUsecase(repo, cfg)
		identifier := "user@example.com"
		code := "123456"
		otpData := &entities.OTP{ID: "uuid-123", Identifier: identifier, OTPCode: code}
		repo.EXPECT().FindActive(ctx, identifier, code).Return(otpData, nil)
		repo.EXPECT().UpdateStatus(ctx, otpData.ID, entities.OTPStatusValidated).Return(nil)
		success, err := uc.VerifyOTP(ctx, identifier, code)
		assert.NoError(t, err)
		assert.True(t, success)
	})

	t.Run("failed when otp not found or expired", func(t *testing.T) {
		repo := mocks.NewOTPRepository(t)
		uc := NewOTPUsecase(repo, cfg)

		identifier := "user@example.com"
		code := "999999"

		repo.EXPECT().FindActive(ctx, identifier, code).Return(nil, nil)

		success, err := uc.VerifyOTP(ctx, identifier, code)

		assert.Error(t, err)
		assert.False(t, success)
		assert.Contains(t, err.Error(), entities.ErrOTPNotFound.Error())
	})
}
