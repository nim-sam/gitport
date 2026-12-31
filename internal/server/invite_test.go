package server

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/gitport-dev/gitport/internal/config"
	"github.com/gitport-dev/gitport/internal/database"
	"github.com/gitport-dev/gitport/internal/invite"
	"github.com/gitport-dev/gitport/internal/logger"
	"github.com/gitport-dev/gitport/internal/model"
	"github.com/gitport-dev/gitport/internal/repository"
	"github.com/gitport-dev/gitport/internal/sshkey"
)

// startTestServer runs a GitPort server on a free loopback port over a fresh
// database in a temporary root, and returns its address.
func startTestServer(t *testing.T) string {
	t.Helper()

	logger.SetOutput(io.Discard)
	root := t.TempDir()
	if err := database.Init(root); err != nil {
		t.Fatal(err)
	}
	// Close the database once the server stops, before the temporary root is
	// removed: Windows cannot delete a file that is still open
	t.Cleanup(func() {
		if sqlDB, err := database.DB.DB(); err == nil {
			sqlDB.Close()
		}
	})
	repository.Migrate()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	ln.Close()

	s := New(root, config.Config{})
	s.Host, s.Port = "127.0.0.1", port
	s.Ready = make(chan struct{})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	select {
	case <-s.Ready:
	case err := <-done:
		t.Fatalf("server exited: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("server did not start")
	}
	return ln.Addr().String()
}

func newSigner(t *testing.T) gossh.Signer {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := gossh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func dial(addr, user string, signer gossh.Signer) (*gossh.Client, error) {
	return gossh.Dial("tcp", addr, &gossh.ClientConfig{
		User:            user,
		Auth:            []gossh.AuthMethod{gossh.PublicKeys(signer)},
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	})
}

// runSession opens a session without a PTY and returns its stderr. The
// session is refused by activeterm after the invite middleware has run, which
// is all these tests need.
func runSession(t *testing.T, client *gossh.Client) string {
	t.Helper()
	sess, err := client.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	var stderr bytes.Buffer
	sess.Stderr = &stderr
	_ = sess.Run("hello")
	return stderr.String()
}

func resetInviteLimiter() {
	inviteLimiter.Lock()
	inviteLimiter.fails = map[string][]time.Time{}
	inviteLimiter.Unlock()
}

func TestInviteFlow(t *testing.T) {
	addr := startTestServer(t)
	resetInviteLimiter()

	code, err := invite.Issue("Alice", "alice@example.com", model.ReadWrite, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	key := newSigner(t)

	// An unknown key without an invite is refused.
	if c, err := dial(addr, "git", key); err == nil {
		c.Close()
		t.Fatal("unregistered key connected without an invite")
	}

	// The invite lets the key in and registers it, whatever the code's case.
	client, err := dial(addr, invite.UserPrefix+strings.ToLower(code), key)
	if err != nil {
		t.Fatalf("invite was refused: %v", err)
	}
	stderr := runSession(t, client)
	client.Close()
	if !strings.Contains(stderr, "Welcome to GitPort, Alice") {
		t.Errorf("no welcome message, stderr: %q", stderr)
	}

	user, err := repository.UserRepo.First("name = ?", "Alice")
	if err != nil {
		t.Fatalf("invited user was not created: %v", err)
	}
	if user.Email != "alice@example.com" || user.AccessLevel != model.ReadWrite {
		t.Errorf("user created with wrong details: %+v", user)
	}
	if !sshkey.Matches(user.SshKey, key.PublicKey()) {
		t.Errorf("stored key %q does not match the client key", user.SshKey)
	}

	inv, err := repository.InviteRepo.First("code_hash = ?", invite.Hash(code))
	if err != nil {
		t.Fatal(err)
	}
	if inv.UsedAt == nil || inv.UserID == nil || *inv.UserID != user.ID {
		t.Errorf("invite not marked as redeemed by the new user: %+v", inv)
	}

	// From now on the key works with any username, no invite needed.
	client, err = dial(addr, "git", key)
	if err != nil {
		t.Fatalf("registered key was refused: %v", err)
	}
	client.Close()

	// The used code lets no other key in.
	if c, err := dial(addr, invite.UserPrefix+code, newSigner(t)); err == nil {
		c.Close()
		t.Fatal("a used invite let a second key in")
	}
}

func TestInviteExpired(t *testing.T) {
	addr := startTestServer(t)
	resetInviteLimiter()

	code, err := invite.Issue("Bob", "", model.ReadOnly, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if c, err := dial(addr, invite.UserPrefix+code, newSigner(t)); err == nil {
		c.Close()
		t.Fatal("expired invite let a key in")
	}
}

func TestInviteRateLimit(t *testing.T) {
	addr := startTestServer(t)
	resetInviteLimiter()

	code, err := invite.Issue("Carol", "", model.ReadOnly, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	for range inviteMaxFails {
		if c, err := dial(addr, "invite-2222-2222", newSigner(t)); err == nil {
			c.Close()
			t.Fatal("wrong code let a key in")
		}
	}

	// After too many failures even the right code is refused from this IP.
	if c, err := dial(addr, invite.UserPrefix+code, newSigner(t)); err == nil {
		c.Close()
		t.Fatal("rate limit did not apply")
	}
}

func TestInviteOwnerRefused(t *testing.T) {
	startTestServer(t)
	if _, err := invite.Issue("Mallory", "", model.Owner, time.Hour); err == nil {
		t.Fatal("issued an invite with the owner role")
	}
}

func TestRedeemInviteOnce(t *testing.T) {
	startTestServer(t)

	code, err := invite.Issue("Dave", "", model.ReadWrite, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	inv, err := repository.FindUsableInvite(invite.Hash(code), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	// Two clients race to redeem the same invite with different keys.
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for range 2 {
		key := newSigner(t).PublicKey()
		wg.Go(func() {
			if _, err := repository.RedeemInvite(inv.ID, key, time.Now()); err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		})
	}
	wg.Wait()

	users, err := repository.UserRepo.All()
	if err != nil {
		t.Fatal(err)
	}
	if successes != 1 || len(users) != 1 {
		t.Fatalf("got %d redemptions and %d users, want exactly 1 of each", successes, len(users))
	}
}

func TestRedeemInviteRegisteredKey(t *testing.T) {
	startTestServer(t)

	key := newSigner(t).PublicKey()
	repository.UserRepo.Save(model.User{
		Name:   "Erin",
		SshKey: strings.TrimSpace(string(gossh.MarshalAuthorizedKey(key))),
	})

	code, err := invite.Issue("Erin again", "", model.ReadWrite, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	inv, err := repository.FindUsableInvite(invite.Hash(code), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.RedeemInvite(inv.ID, key, time.Now()); err != repository.ErrKeyRegistered {
		t.Fatalf("got %v, want ErrKeyRegistered", err)
	}
	if _, err := repository.FindUsableInvite(invite.Hash(code), time.Now()); err != nil {
		t.Error("invite was consumed even though redemption failed")
	}
}

func TestInviteHost(t *testing.T) {
	s := Server{Name: "My Repo"}
	if got := s.inviteHost(); got != "my-repo.local" {
		t.Errorf("before Run: got %q, want the mDNS name", got)
	}
	s.dialHost = "192.168.1.20"
	if got := s.inviteHost(); got != "192.168.1.20" {
		t.Errorf("after an mDNS failure: got %q, want the announced IP", got)
	}
}

func TestInviteRenew(t *testing.T) {
	addr := startTestServer(t)
	resetInviteLimiter()

	oldCode, err := invite.Issue("Frank", "", model.ReadOnly, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	inv, err := repository.InviteRepo.First("code_hash = ?", invite.Hash(oldCode))
	if err != nil {
		t.Fatal(err)
	}

	newCode, expiresAt, err := invite.Renew(inv.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if newCode == oldCode || time.Until(expiresAt) < 59*time.Minute {
		t.Fatalf("renewal kept the code or expiry: %q, %v", newCode, expiresAt)
	}

	// The old code is gone, the new one redeems the same invite.
	if c, err := dial(addr, invite.UserPrefix+oldCode, newSigner(t)); err == nil {
		c.Close()
		t.Fatal("old code still works after renewal")
	}
	client, err := dial(addr, invite.UserPrefix+newCode, newSigner(t))
	if err != nil {
		t.Fatalf("new code was refused: %v", err)
	}
	runSession(t, client)
	client.Close()
	if _, err := repository.UserRepo.First("name = ?", "Frank"); err != nil {
		t.Fatal("renewed invite did not create its user")
	}

	// A redeemed invite cannot be renewed.
	if _, _, err := invite.Renew(inv.ID, time.Hour); err != repository.ErrInviteUnavailable {
		t.Fatalf("renewing a used invite: got %v, want ErrInviteUnavailable", err)
	}
}
