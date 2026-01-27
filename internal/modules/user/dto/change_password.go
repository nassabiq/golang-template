package dto

type ChangePasswordDto struct {
	OldPassword     string `validate:"required,min=8"`
	NewPassword     string `validate:"required,min=8"`
	ConfirmPassword string `validate:"required,eqfield=NewPassword"`
}
