package service

import "errors"

var (
	ErrNotFound          = errors.New("resource not found")
	ErrCodeAlreadyExists = errors.New("code already exists")
	ErrKeyAlreadyExists  = errors.New("key already exists")
	ErrInvalidStatus     = errors.New("invalid status transition")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrInvalidParam      = errors.New("invalid parameter")
	ErrInvalidApp        = errors.New("invalid app_key or package_name")
)
