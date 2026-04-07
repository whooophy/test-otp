package handler

import (
	"errors"
	"net/http"

	"github.com/arifkurniawan200/test/otp/internal/domain/entities"
	"github.com/gin-gonic/gin"
)

func NewOtpHandler(OtpUsecase entities.OTPUsecase) OTPHandler {
	return OTPHandler{
		OTPUsecase: OtpUsecase,
	}
}

type OTPHandler struct {
	OTPUsecase entities.OTPUsecase
}

func (h *OTPHandler) RequestOTP(c *gin.Context) {
	var req entities.SendOtpRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid input"})
		return
	}

	code, err := h.OTPUsecase.GenerateOTP(c.Request.Context(), req.UserID)
	if err != nil {
		status, message := mapOTPError(err)
		c.JSON(status, gin.H{"message": message})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": req.UserID,
		"message": "OTP sent successfully",
		"code":    code,
	})
}

func (h *OTPHandler) VerifyOTP(c *gin.Context) {
	var req entities.VerifyOtpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid input"})
		return
	}

	success, err := h.OTPUsecase.VerifyOTP(c.Request.Context(), req.UserID, req.Code)
	if err != nil {
		status, message := mapOTPError(err)
		c.JSON(status, gin.H{"message": message})
		return
	}

	if !success {
		c.JSON(http.StatusBadRequest, gin.H{"message": "verification failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": req.UserID,
		"message": "OTP verified",
	})
}

func mapOTPError(err error) (int, string) {
	switch {
	case errors.Is(err, entities.ErrOTPNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, entities.ErrOTPExpired),
		errors.Is(err, entities.ErrOTPInvalid),
		errors.Is(err, entities.ErrOTPAlreadyVerified),
		errors.Is(err, entities.ErrOTPStillActive):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}
