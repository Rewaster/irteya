package domain

import "github.com/google/uuid"

// User is the core domain entity for a user.
// fullname is derived as firstname + " " + lastname at API/response level.
type User struct {
	ID           uuid.UUID
	Firstname    string
	Lastname     string
	Age          int
	IsMarried    bool
	PasswordHash string
}

// Fullname returns firstname + " " + lastname.
func (u *User) Fullname() string {
	if u == nil {
		return ""
	}
	if u.Lastname == "" {
		return u.Firstname
	}
	return u.Firstname + " " + u.Lastname
}
