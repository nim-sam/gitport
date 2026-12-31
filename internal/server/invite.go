package server

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"

	"github.com/gitport-dev/gitport/internal/invite"
	"github.com/gitport-dev/gitport/internal/logger"
	"github.com/gitport-dev/gitport/internal/model"
	"github.com/gitport-dev/gitport/internal/repository"
)

// inviteCtxKey holds, on the connection context, the ID of the invite that
// authorized an otherwise unknown key. It is set during authentication and
// consumed by inviteMiddleware.
type inviteCtxKey struct{}

const (
	// Failed invite attempts allowed per client IP within inviteFailWindow
	// before further attempts from that IP are refused outright.
	inviteMaxFails   = 5
	inviteFailWindow = time.Minute
)

// inviteLimiter counts failed invite attempts per client IP. A Server value is
// copied during wiring, so like commitSyncMu it lives at package level.
var inviteLimiter = struct {
	sync.Mutex
	fails map[string][]time.Time
}{fails: map[string][]time.Time{}}

// inviteAllowed reports whether ip may try another invite code, pruning
// failures that fell out of the window.
func inviteAllowed(ip string, now time.Time) bool {
	inviteLimiter.Lock()
	defer inviteLimiter.Unlock()

	recent := inviteLimiter.fails[ip][:0]
	for _, t := range inviteLimiter.fails[ip] {
		if now.Sub(t) < inviteFailWindow {
			recent = append(recent, t)
		}
	}
	if len(recent) == 0 {
		delete(inviteLimiter.fails, ip)
	} else {
		inviteLimiter.fails[ip] = recent
	}
	return len(recent) < inviteMaxFails
}

// inviteFailed records a failed invite attempt from ip.
func inviteFailed(ip string, now time.Time) {
	inviteLimiter.Lock()
	defer inviteLimiter.Unlock()
	inviteLimiter.fails[ip] = append(inviteLimiter.fails[ip], now)
}

// clientIP returns the host part of the connection's remote address.
func clientIP(ctx ssh.Context) string {
	host, _, err := net.SplitHostPort(ctx.RemoteAddr().String())
	if err != nil {
		return ctx.RemoteAddr().String()
	}
	return host
}

// authorizeInvite accepts an unknown key when the SSH username carries a valid
// invite code, remembering the invite on ctx for inviteMiddleware. Nothing is
// written here: authentication can run once per key the client offers, so the
// key is only claimed once a session actually opens.
func authorizeInvite(ctx ssh.Context) bool {
	code, ok := invite.FromSSHUser(ctx.User())
	if !ok {
		return false
	}

	now := time.Now()
	ip := clientIP(ctx)
	if !inviteAllowed(ip, now) {
		logger.Warn("invite attempt rate limited", "ip", ip)
		return false
	}

	inv, err := repository.FindUsableInvite(invite.Hash(code), now)
	if err != nil {
		inviteFailed(ip, now)
		logger.Warn("invite rejected", "ip", ip, "err", err)
		return false
	}

	ctx.SetValue(inviteCtxKey{}, inv.ID)
	return true
}

// inviteMiddleware redeems the invite that authorized the connection, if any:
// it creates the invited user with the session's public key, so every later
// connection with that key logs in normally. Sessions not authorized by an
// invite pass straight through.
func (s Server) inviteMiddleware() wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			id, ok := sess.Context().Value(inviteCtxKey{}).(uint)
			if !ok {
				next(sess)
				return
			}

			user, err := repository.RedeemInvite(id, sess.PublicKey(), time.Now())
			if err != nil {
				logger.Warn("invite redemption failed", "ip", clientIP(sess.Context()), "err", err)
				wish.Fatalln(sess, "GitPort: "+err.Error())
				return
			}

			logger.Info("invite redeemed", "user", user.Name, "access", accessName(user.AccessLevel))

			// Stderr, so a git command redeeming the invite keeps a clean
			// protocol stream on stdout; git shows it as a remote message.
			fmt.Fprintf(sess.Stderr(), "Welcome to GitPort, %s. Your key is now registered with %s access.\r\n",
				user.Name, accessName(user.AccessLevel))

			next(sess)
		}
	}
}

// accessName renders an access level for messages.
func accessName(level model.AccessLevel) string {
	switch level {
	case model.ReadOnly:
		return "read-only"
	case model.ReadWrite:
		return "read & write"
	case model.Admin:
		return "admin"
	case model.Owner:
		return "owner"
	}
	return "unknown"
}
