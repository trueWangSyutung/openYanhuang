package service

import "errors"

var (
	ErrNotFound            = errors.New("resource not found")
	ErrCodeAlreadyExists   = errors.New("code already exists")
	ErrKeyAlreadyExists    = errors.New("key already exists")
	ErrInvalidStatus       = errors.New("invalid status transition")
	ErrConflict            = errors.New("sync conflict detected")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrInvalidParam        = errors.New("invalid parameter")
	ErrInvalidApp          = errors.New("invalid app_key or package_name")
	ErrDeviceNotRegistered = errors.New("device is not registered")
	ErrDeviceDisabled      = errors.New("device is disabled or deleted")
	ErrConsentRequired     = errors.New("user consent is required")
	ErrEventValueTooLarge  = errors.New("event property value is too large")
	ErrTooManyEvents       = errors.New("too many events in one request")
)
