// Package userkey finds the SSH public key of the person running GitPort on
// the host, or creates one, so `gitport init` can register the Owner without
// asking them to paste a key.
package userkey

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	gossh "golang.org/x/crypto/ssh"

	"github.com/gitport-dev/gitport/internal/sshkey"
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

// newKeyName is the file name of a created key, matching `ssh-keygen -t
// ed25519`.
const newKeyName = "id_ed25519"

// NewKeyPath returns where Create writes the private key in dir; the public
// key goes next to it with a .pub suffix.
func NewKeyPath(dir string) string {
	return filepath.Join(dir, newKeyName)
}

// CheckCreate reports whether Create can write a key in dir, failing when
// either key file already exists. It lets callers detect the problem before
// asking the user anything.
func CheckCreate(dir string) error {
	private := NewKeyPath(dir)
	for _, path := range []string{private, private + ".pub"} {
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("%s already exists", Display(path))
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// Create generates an ed25519 key pair in dir, in the format and with the
// permissions `ssh-keygen` uses: the private key at id_ed25519 (0600, no
// passphrase) and the public key at id_ed25519.pub (0644). dir is created with
// mode 0700 when missing. Existing files are never overwritten. comment ends
// the public key line; when empty, user@host is used like ssh-keygen does.
func Create(dir, comment string) (Key, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Key{}, err
	}
	if err := CheckCreate(dir); err != nil {
		return Key{}, err
	}
	if comment == "" {
		comment = defaultComment()
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return Key{}, err
	}
	block, err := gossh.MarshalPrivateKey(priv, comment)
	if err != nil {
		return Key{}, err
	}
	sshPub, err := gossh.NewPublicKey(pub)
	if err != nil {
		return Key{}, err
	}
	line := strings.TrimSpace(string(gossh.MarshalAuthorizedKey(sshPub))) + " " + comment

	private := NewKeyPath(dir)
	if err := writeNew(private, pem.EncodeToMemory(block), 0o600); err != nil {
		return Key{}, err
	}
	if err := writeNew(private+".pub", []byte(line+"\n"), 0o644); err != nil {
		// Do not leave a private key without its public half
		os.Remove(private)
		return Key{}, err
	}

	return Key{Path: private + ".pub", AuthorizedKey: line}, nil
}

// writeNew writes data to a file that must not exist yet.
func writeNew(path string, data []byte, perm os.FileMode) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	return f.Close()
}

// defaultComment returns user@host, the comment ssh-keygen puts on new keys.
func defaultComment() string {
	name := "gitport"
	if u, err := user.Current(); err == nil && u.Username != "" {
		name = u.Username
	}
	host, err := os.Hostname()
	if err != nil || host == "" {
		return name
	}
	return name + "@" + host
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
