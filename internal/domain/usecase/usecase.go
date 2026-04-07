package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/arifkurniawan200/test/otp/cmd/config"
	"github.com/arifkurniawan200/test/otp/internal/domain/entities"
	utils "github.com/arifkurniawan200/test/otp/pkg"
	"github.com/labstack/gommon/log"
	"github.com/redis/go-redis/v9"
)

type otpUsecase struct {
	otpRepo entities.OTPRepository
	Config  *config.Config
	Redis   *redis.Client
}

func NewOTPUsecase(repo entities.OTPRepository, cfg *config.Config, redis *redis.Client) entities.OTPUsecase {
	return &otpUsecase{otpRepo: repo, Config: cfg, Redis: redis}
}

func (u *otpUsecase) GenerateOTP(ctx context.Context, userID string) (string, error) {
	existingOTP, _ := u.otpRepo.FindActive(ctx, userID, "")
	if existingOTP != nil {
		return "", entities.ErrOTPStillActive
	}

	code := utils.GenerateRandomNumeric(u.Config.OTP.CodeLength)
	newOTP := &entities.OTP{
		Identifier: userID,
		OTPCode:    code,
		Status:     entities.OTPStatusCreated,
		ExpiresAt:  time.Now().Add(time.Duration(u.Config.OTP.TimeoutMinutes) * time.Minute),
	}

	err := u.otpRepo.Create(ctx, newOTP)
	if err != nil {
		log.Errorf("GenerateOTP.Create: %v", err)
		return "", err
	}

	return code, nil
}

func (u *otpUsecase) VerifyOTP(ctx context.Context, userID, code string) (bool, error) {
	type otpData struct {
		count    int
		isBanned bool
	}
	var otpGet otpData
	otpGet.count = 0
	otpGet.isBanned = false

	val, err := u.Redis.Get(ctx, userID).Result()
	if val != "" && err == nil {
		err = json.Unmarshal([]byte(val), &otpGet)
		if err != nil {
			log.Errorf("VerifyOTP.Unmarshal: %v", err)
			return false, err
		}
	}

	if otpGet.isBanned {
		log.Errorf("VerifyOTP.FindActive: OTP banned")
		return false, entities.ErrOTPInvalid
	}

	otp, err := u.otpRepo.FindActive(ctx, userID, code)
	if err != nil {
		log.Errorf("VerifyOTP.FindActive: %v", err)
		return false, err
	}

	if otp == nil {
		otpGet.count++
		if otpGet.count >= 5 {
			otpGet.isBanned = true
		}
		err = u.Redis.Set(ctx, userID, otpGet, time.Minute).Err()
		if err != nil {
			log.Errorf("VerifyOTP.Set: %v", err)
			return false, err
		}
		log.Errorf("VerifyOTP.FindActive: OTP not found")
		return false, entities.ErrOTPNotFound
	}

	if otp.Status == entities.OTPStatusValidated {
		log.Errorf("VerifyOTP.FindActive: OTP already verified")
		return false, entities.ErrOTPAlreadyVerified
	}

	if otp.ExpiresAt.After(time.Now()) {
		log.Errorf("VerifyOTP.FindActive: OTP expired")
		err = u.otpRepo.ExpireOldOTP(ctx, userID)
		if err != nil {
			log.Errorf("VerifyOTP.ExpireOldOTP: %v", err)
			return false, err
		}
		return false, entities.ErrOTPExpired
	}

	err = u.otpRepo.UpdateStatus(ctx, otp.ID, entities.OTPStatusValidated)
	if err != nil {
		log.Errorf("VerifyOTP.UpdateStatus: %v", err)
		return false, err
	}

	return true, nil
}
