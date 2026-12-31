package files

import "errors"

var (
	ErrNotFound = errors.New("file not found")
	ErrExpired  = errors.New("file expired")
)
