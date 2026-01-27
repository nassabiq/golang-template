package event

import "time"

const EmailVerificationSubject = "auth.email_verification"

type EmailVerificationEvent struct {
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Token     string    `json:"token"`
	ExpiredAt time.Time `json:"expired_at"`
}
