package service

import "errors"

// Public, stable errors the handler layer can rely on.
// Keep these generic and business-oriented (not DB-driver-specific).
var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailTaken         = errors.New("email already taken")
	ErrNotFound           = errors.New("not found")
	ErrInvalidPayload     = errors.New("invalid payload")
)
