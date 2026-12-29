package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/nim-sam/gitport/internal/model"
	orm "github.com/nim-sam/gitport/pkg/mini_orm"
)

// Invite Repository
var InviteRepo = orm.Repository[model.Invite]{}

// ErrInviteUnavailable is returned when an invite is unknown, expired or has
// already been redeemed.
var ErrInviteUnavailable = errors.New("invite is invalid, expired or already used")

// FindUsableInvite returns the open, unexpired invite whose code hashes to
// hash. It never panics, as it runs on the SSH authentication path.
func FindUsableInvite(hash string, now time.Time) (model.Invite, error) {
	inv, err := InviteRepo.First("code_hash = ? AND used_at IS NULL AND expires_at > ?", hash, now)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return inv, ErrInviteUnavailable
	}
	return inv, err
}
