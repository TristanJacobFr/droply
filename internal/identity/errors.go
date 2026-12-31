package identity

import "errors"

var (
	ErrInvalidAccountType = errors.New("invalid account role")
	ErrAccountNotFound    = errors.New("account not found")
	ErrInvalidSession     = errors.New("invalid or expired session")
	ErrExchange           = errors.New("exchange OAuth code")
	ErrFetchProfile       = errors.New("fetch provider profile")
	ErrInvalidProfile     = errors.New("invalid provider profile")
	ErrSaveAccount        = errors.New("save account")
	ErrCreateSession      = errors.New("create session")
)
