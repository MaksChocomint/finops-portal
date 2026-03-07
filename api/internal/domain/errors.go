package domain

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type BadRequestError struct {
	Message string
}

func (e BadRequestError) Error() string {
	return e.Message
}

func NewBadRequest(message string) error {
	return BadRequestError{Message: message}
}

func IsBadRequest(err error) bool {
	var badRequestErr BadRequestError
	return errors.As(err, &badRequestErr)
}
