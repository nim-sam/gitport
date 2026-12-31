package userlist

import (
	"fmt"
	"time"

	"github.com/gitport-dev/gitport/internal/model"
)

// User Item definition. An item is either a registered user or a pending
// invite, told apart by invite; IDs are only unique within each kind.

type userItem struct {
	id          uint
	sshKey      string
	name        string
	email       string
	accessLevel model.AccessLevel

	invite    bool
	expiresAt time.Time
}

// User's list.Item implementation

func (i userItem) FilterValue() string { return i.name }
func (i userItem) Title() string {
	if i.email == "" {
		return i.name
	}
	return i.name + " <" + i.email + ">"
}
func (i userItem) Description() string {

	access := accessLabel(i.accessLevel)

	if i.invite {
		remaining := time.Until(i.expiresAt)
		if remaining <= 0 {
			return fmt.Sprintf("%s Invite expired", access)
		}
		return fmt.Sprintf("%s Invite pending, expires in %s", access, humanDuration(remaining))
	}

	return fmt.Sprintf("%s %s", access, i.sshKey)
}

// accessLabel renders an access level as the list shows it.
func accessLabel(level model.AccessLevel) string {
	switch level {
	case model.ReadOnly:
		return "(Read)"
	case model.ReadWrite:
		return "(Write)"
	case model.Admin:
		return "(Admin)"
	case model.Owner:
		return "(Owner)"
	}
	return ""
}

// humanDuration renders a positive duration coarsely: days, hours or minutes.
func humanDuration(d time.Duration) string {
	switch {
	case d >= 48*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	case d >= time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dm", max(1, int(d.Minutes())))
	}
}
