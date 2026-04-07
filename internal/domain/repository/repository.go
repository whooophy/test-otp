package repository

import (
	"context"
	"database/sql"

	"github.com/arifkurniawan200/test/otp/internal/domain/entities"
)

type postgresOTPRepo struct {
	db *sql.DB
}

func NewPostgresOTPRepository(db *sql.DB) entities.OTPRepository {
	return &postgresOTPRepo{db}
}

func (r *postgresOTPRepo) ExpireOldOTP(ctx context.Context, userID string) error {
	query := `UPDATE otps SET status = 'expired' WHERE identifier = $1 AND status = 'created'`
	_, err := r.db.ExecContext(ctx, query, userID)
	return err
}

func (r *postgresOTPRepo) Create(ctx context.Context, otp *entities.OTP) error {
	query := `INSERT INTO otps (identifier, otp_code, status, expires_at) 
              VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query,
		otp.Identifier,
		otp.OTPCode,
		otp.Status,
		otp.ExpiresAt,
	)
	return err
}

func (r *postgresOTPRepo) FindActive(ctx context.Context, userID, code string) (*entities.OTP, error) {
	var otp entities.OTP
	query := `SELECT id, identifier, otp_code, status FROM otps 
              WHERE identifier = $1 AND status = 'created' AND expires_at > NOW()`

	args := []interface{}{userID}
	if code != "" {
		query += " AND otp_code = $2"
		args = append(args, code)
	}
	query += " LIMIT 1"

	err := r.db.QueryRowContext(ctx, query, args...).Scan(&otp.ID, &otp.Identifier, &otp.OTPCode, &otp.Status)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &otp, nil
}

func (r *postgresOTPRepo) UpdateStatus(ctx context.Context, id string, status entities.OTPStatus) error {
	query := `
        UPDATE otps 
        SET status = $1::otp_status_enum, 
            verified_at = CASE 
                WHEN $1::text = 'validated' THEN NOW() 
                ELSE NULL 
            END 
        WHERE id = $2`

	_, err := r.db.ExecContext(ctx, query, string(status), id)
	return err
}
