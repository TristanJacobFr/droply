package files

import "errors"

var (
	ErrInvalidPageSize = errors.New("invalid page size")
	ErrNotFound        = errors.New("file not found")
	ErrQuotaExceeded   = errors.New("storage quota exceeded")
	ErrTooLarge        = errors.New("file too large")
	ErrInvalidName     = errors.New("invalid file name")
	ErrInvalidTTL      = errors.New("invalid duration")
	ErrUploadExpired   = errors.New("upload no longer pending")
	ErrExpired         = errors.New("file expired")
)
