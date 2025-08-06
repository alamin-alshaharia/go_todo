package models

import "time"

type User struct {
	ID                      int       `json:"id" db:"id"`
	Username                string    `json:"username" db:"username" binding:"required,min=3"`
	Email                   string    `json:"email" db:"email" binding:"required,email"`
	Password                string    `json:"password" db:"password" binding:"required,min=8"`
	EmailVerified           bool      `json:"email_verified" db:"email_verified"`
	VerificationToken       string    `json:"-" db:"verification_token"` // not in JSON
	VerificationTokenExpiry time.Time `json:"-" db:"verification_token_expiry"`
	ResetToken              string    `json:"-" db:"reset_token"`
	ResetTokenExpiry        time.Time `json:"-" db:"reset_token_expiry"`
}
