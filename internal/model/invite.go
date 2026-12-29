package model

import (
	"time"

	"gorm.io/gorm"
)

// Invite is a one-time pass that lets a person without a registered SSH key
// connect once. Redeeming it creates a User from the invite's details and the
// key the client authenticated with, after which that key logs in as usual.
//
// Only the SHA-256 of the code is stored, so the plain code is shown once when
// the invite is issued and cannot be recovered from the database.
type Invite struct {
	gorm.Model
	CodeHash    string `gorm:"uniqueIndex"`
	Name        string
	Email       string
	AccessLevel AccessLevel
	ExpiresAt   time.Time

	// Set when the invite is redeemed; nil while it is still open.
	UsedAt *time.Time
	UserID *uint
}

// Usable reports whether the invite can still be redeemed at now.
func (i Invite) Usable(now time.Time) bool {
	return i.UsedAt == nil && now.Before(i.ExpiresAt)
}
