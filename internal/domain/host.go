package domain

import "errors"

var (
	ErrHostPINNotSet     = errors.New("host PIN not set")
	ErrHostPINAlreadySet = errors.New("host PIN already set")
	ErrHostPINInvalid    = errors.New("invalid host PIN")
	ErrHostRateLimited   = errors.New("too many PIN attempts")
	ErrPINFormat         = errors.New("PIN must be 4-8 digits")
)
