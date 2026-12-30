// Package userkey finds the SSH public key of the person running GitPort on
// the host, so `gitport init` can register the Owner without asking them to
// paste a key.
package userkey

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/nim-sam/gitport/internal/sshkey"
)

// names lists the key files looked up, in order of preference. They are all
// identities OpenSSH offers by default, so the Owner can connect from this
// machine without extra configuration.
var names = []string{"id_ed25519", "id_ed25519_sk", "id_ecdsa", "id_ecdsa_sk", "id_rsa"}

// ErrNotFound is returned when no usable public key is found.
var ErrNotFound = errors.New("no SSH public key found")

// Key is a public key found on the host.
type Key struct {
	// Path of the public key file
	Path string

	// The key in authorized_keys form, as stored on a user
	AuthorizedKey string
}

// Dir returns the current user's SSH directory, ~/.ssh.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ssh"), nil
}

// Find returns the first valid public key in dir, following the order of
// names. Files that are missing, unreadable or not a public key are skipped.
// It returns ErrNotFound when none is usable.
func Find(dir string) (Key, error) {
	for _, name := range names {
		path := filepath.Join(dir, name+".pub")
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		line := strings.TrimSpace(string(data))
		if _, err := sshkey.Parse(line); err != nil {
			continue
		}
		return Key{Path: path, AuthorizedKey: line}, nil
	}
	return Key{}, ErrNotFound
}

// Display shortens path for messages, replacing the home directory with ~.
func Display(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if rel, err := filepath.Rel(home, path); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.Join("~", rel)
	}
	return path
}
