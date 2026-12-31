package dashboard

import (
	"fmt"
	"reflect"
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gitport-dev/gitport/internal/model"
	"github.com/gitport-dev/gitport/internal/repository"
)

/*
 * The dashboard keeps its data current while it is open: every refreshInterval
 * a snapshot of the database is loaded in a command, off the update loop, and
 * applied to the components whose data changed. Each component keeps its
 * selection by identity, so open pop-ups, filters and scroll positions are not
 * disturbed. Commits carry their diffs, so they are only loaded when a cheap
 * fingerprint of the table changes, and only logs newer than the last one
 * shown are fetched.
 */

// refreshInterval is how often the dashboard reloads its data.
const refreshInterval = 2 * time.Second

// refreshMsg carries a snapshot of the dashboard's data.
type refreshMsg struct {
	users   []model.User
	invites []model.Invite

	// Log entries newer than the last one the dashboard shows
	logs []model.Log

	// The commits table's fingerprint, and its commits when the fingerprint
	// differed from the dashboard's (commitsLoaded)
	commitsFingerprint string
	commits            []model.Commit
	commitsLoaded      bool

	// Set when the snapshot could not be loaded; the refresh is skipped
	err error
}

// scheduleRefresh loads the next snapshot after refreshInterval.
func (m Model) scheduleRefresh() tea.Cmd {
	lastLogID, fingerprint := m.lastLogID, m.commitsFingerprint
	return tea.Tick(refreshInterval, func(time.Time) tea.Msg {
		return loadSnapshot(lastLogID, fingerprint)
	})
}

// loadSnapshot reads the dashboard's data from the database. Logs are read
// after lastLogID, and commits only when their fingerprint differs from
// fingerprint.
func loadSnapshot(lastLogID uint, fingerprint string) (msg refreshMsg) {
	// The repositories panic on database errors; a failed refresh must not
	// take the session down
	defer func() {
		if r := recover(); r != nil {
			msg = refreshMsg{err: fmt.Errorf("refresh failed: %v", r)}
		}
	}()

	var err error
	if msg.users, err = repository.UserRepo.All(); err != nil {
		return refreshMsg{err: err}
	}
	if msg.invites, err = repository.FindOpenInvites(); err != nil {
		return refreshMsg{err: err}
	}
	if msg.logs, err = repository.LogsAfter(lastLogID); err != nil {
		return refreshMsg{err: err}
	}
	if msg.commitsFingerprint, err = repository.CommitsFingerprint(); err != nil {
		return refreshMsg{err: err}
	}
	if msg.commitsFingerprint != fingerprint {
		msg.commits = repository.LoadCommitsNewestFirst()
		msg.commitsLoaded = true
	}
	return msg
}

// applyRefresh updates the components whose data changed in the snapshot and
// returns their commands.
func (m *Model) applyRefresh(msg refreshMsg) tea.Cmd {
	if msg.err != nil {
		return nil
	}

	var cmds []tea.Cmd

	// Users and invites
	if !sameRecords(msg.users, m.userList.UserData) || !sameRecords(msg.invites, m.userList.InviteData) {
		cmds = append(cmds, m.userList.Refresh(msg.users, msg.invites))
	}

	// Logs
	if n := len(msg.logs); n > 0 {
		m.serverLogs.AppendLogs(msg.logs)
		m.lastLogID = msg.logs[n-1].ID
	}

	// Commits
	if msg.commitsLoaded {
		m.commitsFingerprint = msg.commitsFingerprint
		if !sameHashes(msg.commits, m.commits) {
			m.commits = msg.commits
			m.commitGraph.SetCommits(msg.commits)
			cmds = append(cmds, m.commitHistory.SetCommits(msg.commits))
		}
	}

	// The user detail panel also shows activity and commits, which change
	// without the user record changing
	user, _ := m.userList.GetSelectedUser()
	m.showUser(user)

	return tea.Batch(cmds...)
}

// sameRecords reports whether two record lists are identical, treating nil and
// empty lists alike.
func sameRecords[T any](a, b []T) bool {
	return slices.EqualFunc(a, b, func(x, y T) bool { return reflect.DeepEqual(x, y) })
}

// sameHashes reports whether two commit lists hold the same commits in the
// same order.
func sameHashes(a, b []model.Commit) bool {
	return slices.EqualFunc(a, b, func(x, y model.Commit) bool { return x.Hash == y.Hash })
}

// lastID returns the highest ID among logs, or zero.
func lastID(logs []model.Log) uint {
	var id uint
	for _, l := range logs {
		id = max(id, l.ID)
	}
	return id
}
