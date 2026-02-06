package domain

import "errors"

var (
	ErrUserTooYoung      = errors.New("user must be at least 18 years old")
	ErrPasswordTooShort  = errors.New("password must be at least 8 characters")
	ErrProductOutOfStock = errors.New("product is out of stock")
	ErrNotFound          = errors.New("not found")
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidQuantity   = errors.New("quantity must be positive")
)
