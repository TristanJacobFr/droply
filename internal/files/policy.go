package files

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Policy struct {
	MaxUploadBytes  int64
	MaxStorageBytes int64
	// PendingTTL must exceed the maximum duration of a transfer.
	PendingTTL time.Duration
}

func (p Policy) validateName(name string) error {
	if name == "" || name == "." || name == ".." || len(name) > 255 || !utf8.ValidString(name) || strings.ContainsFunc(name, unicode.IsControl) {
		return ErrInvalidName
	}
	return nil
}

func (Policy) duration(value string) (time.Duration, error) {
	switch value {
	case "", "1h":
		return time.Hour, nil
	case "24h":
		return 24 * time.Hour, nil
	default:
		return 0, ErrInvalidTTL
	}
}
