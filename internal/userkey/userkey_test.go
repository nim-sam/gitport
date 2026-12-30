package userkey

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gossh "golang.org/x/crypto/ssh"
)

// writePublicKey writes a fresh ed25519 public key to dir/name.pub and returns
// it in authorized_keys form.
func writePublicKey(t *testing.T, dir, name string) string {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sshPub, err := gossh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	line := strings.TrimSpace(string(gossh.MarshalAuthorizedKey(sshPub))) + " someone@host"
	if err := os.WriteFile(filepath.Join(dir, name+".pub"), []byte(line+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return line
}

func TestFindPrefersEd25519(t *testing.T) {
	dir := t.TempDir()
	writePublicKey(t, dir, "id_rsa")
	want := writePublicKey(t, dir, "id_ed25519")

	key, err := Find(dir)
	if err != nil {
		t.Fatal(err)
	}
	if key.Path != filepath.Join(dir, "id_ed25519.pub") || key.AuthorizedKey != want {
		t.Fatalf("got %+v, want id_ed25519.pub with its key", key)
	}
}

func TestFindFallsBack(t *testing.T) {
	dir := t.TempDir()
	want := writePublicKey(t, dir, "id_rsa")

	// Not a key, so it is skipped
	os.WriteFile(filepath.Join(dir, "id_ed25519.pub"), []byte("garbage\n"), 0o644)

	key, err := Find(dir)
	if err != nil {
		t.Fatal(err)
	}
	if key.Path != filepath.Join(dir, "id_rsa.pub") || key.AuthorizedKey != want {
		t.Fatalf("got %+v, want id_rsa.pub", key)
	}
}

func TestFindNone(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "known_hosts"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "other.pub"), []byte("x"), 0o644)

	if _, err := Find(dir); err != ErrNotFound {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
	if _, err := Find(filepath.Join(dir, "missing")); err != ErrNotFound {
		t.Fatalf("missing directory: got %v, want ErrNotFound", err)
	}
}

func TestDisplay(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if got := Display(filepath.Join(home, ".ssh", "id_ed25519.pub")); got != filepath.Join("~", ".ssh", "id_ed25519.pub") {
		t.Errorf("got %q", got)
	}
	if got := Display("/etc/ssh/key.pub"); got != "/etc/ssh/key.pub" {
		t.Errorf("path outside home changed: %q", got)
	}
}
