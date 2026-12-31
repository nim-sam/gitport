// Package invite generates and checks the one-time codes that let a new user
// register their SSH key by connecting as "invite-XXXX-XXXX@host".
package invite

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/gitport-dev/gitport/internal/model"
	"github.com/gitport-dev/gitport/internal/repository"
)

const (
	// DefaultTTL is how long an invite stays redeemable when issued.
	DefaultTTL = 24 * time.Hour

	// UserPrefix marks an SSH username as carrying an invite code.
	UserPrefix = "invite-"

	// codeLength is the number of random characters in a code. With the
	// 32-character alphabet that is 40 bits, plenty for a code that expires
	// and works once.
	codeLength = 8

	// alphabet leaves out look-alikes (0/O, 1/I) so codes survive being
	// read aloud or retyped. L stays because 1 is gone. Exactly 32 characters.
	alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
)

// Generate returns a new random code, formatted as "XXXX-XXXX", and the hash
// to store for it.
func Generate() (code, hash string, err error) {
	buf := make([]byte, codeLength)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}

	var b strings.Builder
	for i, v := range buf {
		if i == codeLength/2 {
			b.WriteByte('-')
		}
		// 256 is a multiple of 32, so the modulo introduces no bias.
		b.WriteByte(alphabet[int(v)%len(alphabet)])
	}

	code = b.String()
	return code, Hash(code), nil
}

// Normalize reduces a code as typed to its canonical form: the "invite-"
// prefix, dashes and surrounding spaces are dropped and letters uppercased.
func Normalize(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToLower(s), UserPrefix) {
		s = s[len(UserPrefix):]
	}
	s = strings.ReplaceAll(s, "-", "")
	return strings.ToUpper(s)
}

// Hash returns the hex SHA-256 of the normalized code. Equivalent spellings
// of a code ("7f3k-q9wm", "7F3KQ9WM") hash the same.
func Hash(code string) string {
	sum := sha256.Sum256([]byte(Normalize(code)))
	return hex.EncodeToString(sum[:])
}

// FromSSHUser extracts the code from an SSH username of the form
// "invite-XXXX-XXXX". It returns false for any other username.
func FromSSHUser(user string) (string, bool) {
	if !strings.HasPrefix(strings.ToLower(user), UserPrefix) {
		return "", false
	}
	code := Normalize(user)
	if len(code) != codeLength {
		return "", false
	}
	return code, true
}

// Issue records an invite for a future user and returns the plain code to
// hand to them. The code is not stored and cannot be shown again.
func Issue(name, email string, level model.AccessLevel, ttl time.Duration) (string, error) {
	if level >= model.Owner {
		return "", errors.New("invites cannot grant the owner role")
	}

	code, hash, err := Generate()
	if err != nil {
		return "", err
	}

	inv := model.Invite{
		CodeHash:    hash,
		Name:        name,
		Email:       email,
		AccessLevel: level,
		ExpiresAt:   time.Now().Add(ttl),
	}
	if err := repository.InviteRepo.DB.Create(&inv).Error; err != nil {
		return "", err
	}

	return code, nil
}

// Renew gives an open invite a new code, valid for ttl from now, and returns
// the plain code and its expiry. The previous code stops working.
func Renew(inviteID uint, ttl time.Duration) (string, time.Time, error) {
	code, hash, err := Generate()
	if err != nil {
		return "", time.Time{}, err
	}

	expiresAt := time.Now().Add(ttl)
	if err := repository.RenewInvite(inviteID, hash, expiresAt); err != nil {
		return "", time.Time{}, err
	}

	return code, expiresAt, nil
}
