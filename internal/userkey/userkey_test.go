package userkey

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	t.Setenv("USERPROFILE", home) // the home folder on Windows

	if got := Display(filepath.Join(home, ".ssh", "id_ed25519.pub")); got != filepath.Join("~", ".ssh", "id_ed25519.pub") {
		t.Errorf("got %q", got)
	}
	if got := Display("/etc/ssh/key.pub"); got != "/etc/ssh/key.pub" {
		t.Errorf("path outside home changed: %q", got)
	}
}

func TestCreate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".ssh") // missing, so Create makes it

	key, err := Create(dir, "olive@laptop")
	if err != nil {
		t.Fatal(err)
	}

	// Permissions match ssh-keygen. Windows has no Unix permission bits
	for path, want := range map[string]os.FileMode{dir: 0o700, NewKeyPath(dir): 0o600, NewKeyPath(dir) + ".pub": 0o644} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want && runtime.GOOS != "windows" {
			t.Errorf("%s: mode %o, want %o", filepath.Base(path), got, want)
		}
	}

	// The private key parses and matches the public key
	data, _ := os.ReadFile(NewKeyPath(dir))
	signer, err := gossh.ParsePrivateKey(data)
	if err != nil {
		t.Fatalf("private key does not parse: %v", err)
	}
	pub, err := gossh.ParsePublicKey(signer.PublicKey().Marshal())
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimSpace(string(gossh.MarshalAuthorizedKey(pub))) + " olive@laptop"
	if key.AuthorizedKey != want {
		t.Fatalf("public key %q does not match the private key", key.AuthorizedKey)
	}

	// Find picks the created key up
	found, err := Find(dir)
	if err != nil || found != key {
		t.Fatalf("Find after Create: got %+v, %v", found, err)
	}
}

func TestCreateMatchesSSHKeygen(t *testing.T) {
	keygen, err := exec.LookPath("ssh-keygen")
	if err != nil {
		t.Skip("ssh-keygen not installed")
	}
	dir := t.TempDir()
	key, err := Create(dir, "olive@laptop")
	if err != nil {
		t.Fatal(err)
	}

	// ssh-keygen reads the private key and derives the same public key
	out, err := exec.Command(keygen, "-y", "-f", NewKeyPath(dir)).Output()
	if err != nil {
		t.Fatalf("ssh-keygen cannot read the private key: %v", err)
	}
	if fields := strings.Fields(key.AuthorizedKey); strings.TrimSpace(string(out)) != fields[0]+" "+fields[1] &&
		strings.TrimSpace(string(out)) != key.AuthorizedKey {
		t.Fatalf("ssh-keygen derived %q, want %q", out, key.AuthorizedKey)
	}
}

func TestCreateNeverOverwrites(t *testing.T) {
	for _, existing := range []string{"id_ed25519", "id_ed25519.pub"} {
		dir := t.TempDir()
		path := filepath.Join(dir, existing)
		os.WriteFile(path, []byte("keep me"), 0o600)

		if err := CheckCreate(dir); err == nil {
			t.Errorf("CheckCreate allowed creating over %s", existing)
		}
		if _, err := Create(dir, ""); err == nil {
			t.Errorf("Create succeeded over %s", existing)
		}
		if data, _ := os.ReadFile(path); string(data) != "keep me" {
			t.Errorf("%s was overwritten", existing)
		}
		entries, _ := os.ReadDir(dir)
		if len(entries) != 1 {
			t.Errorf("Create left extra files next to %s", existing)
		}
	}
}

func TestDefaultComment(t *testing.T) {
	if c := defaultComment(); c == "" || strings.ContainsAny(c, " \n") {
		t.Fatalf("bad default comment %q", c)
	}
}
