package repository

import (
	"errors"
	"strings"
	"time"

	"github.com/charmbracelet/ssh"
	gossh "golang.org/x/crypto/ssh"
	"gorm.io/gorm"

	"github.com/gitport-dev/gitport/internal/model"
	"github.com/gitport-dev/gitport/internal/sshkey"
	orm "github.com/gitport-dev/gitport/pkg/mini_orm"
)

// Invite Repository
var InviteRepo = orm.Repository[model.Invite]{}

// ErrInviteUnavailable is returned when an invite is unknown, expired or has
// already been redeemed.
var ErrInviteUnavailable = errors.New("invite is invalid, expired or already used")

// ErrKeyRegistered is returned when the redeeming key already belongs to a
// user, since one key cannot log in as two accounts.
var ErrKeyRegistered = errors.New("this ssh key is already registered")

// FindUsableInvite returns the open, unexpired invite whose code hashes to
// hash. It never panics, as it runs on the SSH authentication path.
func FindUsableInvite(hash string, now time.Time) (model.Invite, error) {
	inv, err := InviteRepo.First("code_hash = ? AND used_at IS NULL AND expires_at > ?", hash, now)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return inv, ErrInviteUnavailable
	}
	return inv, err
}

// RedeemInvite consumes the invite and creates its user with key, in one
// transaction. The conditional update on used_at guarantees an invite is
// redeemed at most once even when two clients race with the same code.
func RedeemInvite(inviteID uint, key ssh.PublicKey, now time.Time) (model.User, error) {
	var user model.User

	err := InviteRepo.DB.Transaction(func(tx *gorm.DB) error {
		var inv model.Invite
		if err := tx.First(&inv, inviteID).Error; err != nil {
			return ErrInviteUnavailable
		}

		var users []model.User
		if err := tx.Find(&users).Error; err != nil {
			return err
		}
		for _, u := range users {
			if sshkey.Matches(u.SshKey, key) {
				return ErrKeyRegistered
			}
		}

		claim := tx.Model(&model.Invite{}).
			Where("id = ? AND used_at IS NULL AND expires_at > ?", inviteID, now).
			Update("used_at", now)
		if claim.Error != nil {
			return claim.Error
		}
		if claim.RowsAffected != 1 {
			return ErrInviteUnavailable
		}

		user = model.User{
			SshKey:      strings.TrimSpace(string(gossh.MarshalAuthorizedKey(key))),
			Name:        inv.Name,
			Email:       inv.Email,
			AccessLevel: inv.AccessLevel,
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		return tx.Model(&model.Invite{}).Where("id = ?", inviteID).Update("user_id", user.ID).Error
	})

	return user, err
}

// OpenInvites returns every invite not yet redeemed, oldest first, including
// expired ones so they stay visible until revoked.
func OpenInvites() []model.Invite {
	invites, err := FindOpenInvites()
	if err != nil {
		panic(err)
	}
	return invites
}

// FindOpenInvites is the non-panicking counterpart to OpenInvites, for
// callers outside the request path such as background refreshes.
func FindOpenInvites() ([]model.Invite, error) {
	var invites []model.Invite
	err := InviteRepo.DB.Where("used_at IS NULL").Order("created_at").Find(&invites).Error
	return invites, err
}

// RevokeInvite deletes an open invite so its code stops working. A redeemed
// invite is left alone, as it records how its user joined.
func RevokeInvite(id uint) error {
	return InviteRepo.DB.Where("id = ? AND used_at IS NULL", id).Delete(&model.Invite{}).Error
}

// RenewInvite replaces the code of an open invite with the one hashing to
// hash and moves its expiry to expiresAt, so the old code stops working. It
// returns ErrInviteUnavailable when the invite was redeemed or revoked.
func RenewInvite(id uint, hash string, expiresAt time.Time) error {
	result := InviteRepo.DB.Model(&model.Invite{}).
		Where("id = ? AND used_at IS NULL", id).
		Updates(map[string]any{"code_hash": hash, "expires_at": expiresAt})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrInviteUnavailable
	}
	return nil
}
