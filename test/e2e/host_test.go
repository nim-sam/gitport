//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/x/xpty"
	gossh "golang.org/x/crypto/ssh"
)

// TestOnThisHost runs GitPort on the machine running the test, with the git
// and ssh clients installed there. It needs no containers, so it is how the
// end-to-end flow is checked on Windows and macOS:
//
//   - alice (Owner) serves a project with `gitport start` and uses it through
//     the `gitport` remote, as `gitport init` sets up
//   - bob (ReadWrite) clones, pushes and pulls
//   - both receive each other's changes, alice opens the dashboard, an
//     unregistered key is turned away, a second server for the same project
//     is refused, and ctrl+c stops the server
func TestOnThisHost(t *testing.T) {
	if testing.Short() {
		t.Skip("end-to-end test skipped in -short mode")
	}
	for _, tool := range []string{"git", "ssh"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("needs %s on PATH", tool)
		}
	}

	work := t.TempDir()
	bin := buildBinaries(t, filepath.Join(work, "bin"))
	keys := filepath.Join(work, "keys")
	knownHosts := filepath.Join(work, "known_hosts")

	alice := newClient(t, "alice", keys, knownHosts)
	bob := newClient(t, "bob", keys, knownHosts)
	stranger := newClient(t, "stranger", keys, knownHosts)

	// alice's project, with history, seeded as a GitPort server
	project := filepath.Join(work, "alice", "project")
	alice.git(t, "", "init", "-q", "-b", "main", project)
	writeFile(t, filepath.Join(project, "README.md"), "# project\n")
	alice.git(t, project, "add", "README.md")
	alice.git(t, project, "commit", "-q", "-m", "initial commit")

	port := freePort(t)
	mustRun(t, bin.seed, "-root", project, "-name", "e2e", "-port", port,
		"-user", "alice|owner|"+alice.pubKey,
		"-user", "bob|readwrite|"+bob.pubKey)

	server := startServer(t, bin.gitport, project)
	waitForPort(t, port, server)

	url := fmt.Sprintf("ssh://git@127.0.0.1:%s/project.git", port)
	alice.git(t, project, "remote", "add", "gitport", url)
	bobRepo := filepath.Join(work, "bob", "project")

	step(t, "bob clones", func(t *testing.T) {
		bob.git(t, "", "clone", "-q", url, bobRepo)
		assertEqual(t, "bob's head", bob.lastSubject(t, bobRepo), "initial commit")
	})

	step(t, "bob pushes and alice pulls", func(t *testing.T) {
		writeFile(t, filepath.Join(bobRepo, "bob.txt"), "notes from bob\n")
		bob.git(t, bobRepo, "add", "bob.txt")
		bob.git(t, bobRepo, "commit", "-q", "-m", "add bob notes")
		bob.git(t, bobRepo, "push", "-q", "origin", "main")

		alice.git(t, project, "pull", "-q", "--ff-only", "gitport", "main")
		assertEqual(t, "alice's head", alice.lastSubject(t, project), "add bob notes")
	})

	step(t, "alice pushes and bob pulls", func(t *testing.T) {
		writeFile(t, filepath.Join(project, "alice.txt"), "notes from alice\n")
		alice.git(t, project, "add", "alice.txt")
		alice.git(t, project, "commit", "-q", "-m", "add alice notes")
		alice.git(t, project, "push", "-q", "gitport", "main")

		bob.git(t, bobRepo, "pull", "-q", "--ff-only")
		assertEqual(t, "bob's head", bob.lastSubject(t, bobRepo), "add alice notes")
	})

	step(t, "alice opens the dashboard", func(t *testing.T) {
		screen := alice.dashboard(t, port)
		for _, want := range []string{"Overview", "Commit History", "Settings"} {
			if !strings.Contains(screen, want) {
				t.Errorf("dashboard output is missing %q\n--- output ---\n%s", want, screen)
			}
		}
	})

	step(t, "an unregistered key is turned away", func(t *testing.T) {
		out, err := stranger.gitErr("", "clone", "-q", url, filepath.Join(work, "stranger"))
		if err == nil {
			t.Fatalf("clone with an unregistered key succeeded:\n%s", out)
		}
	})

	step(t, "a second server for the project is refused", func(t *testing.T) {
		cmd := exec.Command(bin.gitport, "start")
		cmd.Dir = project
		out, _ := cmd.CombinedOutput()
		if !strings.Contains(string(out), "already running") {
			t.Errorf("second server output lacks the lock error:\n%s", out)
		}
	})

	step(t, "ctrl+c stops the server", func(t *testing.T) {
		server.stop(t)
		if c, err := net.DialTimeout("tcp", "127.0.0.1:"+port, time.Second); err == nil {
			c.Close()
			t.Error("the port still accepts connections after the server stopped")
		}
	})
}

type binaries struct{ gitport, seed string }

// buildBinaries builds gitport and the seed tool for this machine into dir.
func buildBinaries(t *testing.T, dir string) binaries {
	t.Helper()
	exe := ""
	if runtime.GOOS == "windows" {
		exe = ".exe"
	}
	b := binaries{
		gitport: filepath.Join(dir, "gitport"+exe),
		seed:    filepath.Join(dir, "seed"+exe),
	}
	root := moduleRoot(t)
	for out, pkg := range map[string]string{b.gitport: "./cmd/gitport", b.seed: "./test/e2e/seed"} {
		cmd := exec.Command("go", "build", "-o", out, pkg)
		cmd.Dir = root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("building %s: %v\n%s", pkg, err, output)
		}
	}
	return b
}

// client is one user, with their own SSH key and git identity.
type client struct {
	name    string
	keyPath string
	pubKey  string
	signer  gossh.Signer
	env     []string
}

func newClient(t *testing.T, name, keyDir, knownHosts string) client {
	t.Helper()
	if err := os.MkdirAll(keyDir, 0700); err != nil {
		t.Fatal(err)
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := gossh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	block, err := gossh.MarshalPrivateKey(priv, name)
	if err != nil {
		t.Fatal(err)
	}

	keyPath := filepath.Join(keyDir, name)
	writeFileMode(t, keyPath, string(pem.EncodeToMemory(block)), 0600)
	writeFile(t, keyPath+".pub", string(gossh.MarshalAuthorizedKey(signer.PublicKey())))

	// Forward slashes keep the paths intact through the shell git runs the
	// ssh command with, and both Windows ssh clients accept them
	sshCmd := fmt.Sprintf("ssh -i %q -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=no -o UserKnownHostsFile=%q -o LogLevel=ERROR",
		filepath.ToSlash(keyPath), filepath.ToSlash(knownHosts))

	home := filepath.Join(filepath.Dir(keyDir), name+"-home")
	if err := os.MkdirAll(home, 0700); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(),
		"GIT_SSH_COMMAND="+sshCmd,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL="+filepath.Join(home, ".gitconfig"),
		"GIT_AUTHOR_NAME="+name, "GIT_AUTHOR_EMAIL="+name+"@example.com",
		"GIT_COMMITTER_NAME="+name, "GIT_COMMITTER_EMAIL="+name+"@example.com",
		"GIT_TERMINAL_PROMPT=0",
	)

	return client{name: name, keyPath: keyPath, pubKey: keyPath + ".pub", signer: signer, env: env}
}

func (c client) gitErr(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = dir, c.env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (c client) git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := c.gitErr(dir, args...)
	if err != nil {
		t.Fatalf("[%s] git %s: %v\n%s", c.name, strings.Join(args, " "), err, out)
	}
	return out
}

func (c client) lastSubject(t *testing.T, repo string) string {
	t.Helper()
	return strings.TrimSpace(c.git(t, repo, "log", "-1", "--format=%s"))
}

// dashboard opens an interactive session with a 120x40 terminal, waits for
// the dashboard to draw and tab to the Commit History tab, quits with ctrl+q,
// and returns what it printed without terminal escape sequences.
func (c client) dashboard(t *testing.T, port string) string {
	t.Helper()
	conn, err := gossh.Dial("tcp", "127.0.0.1:"+port, &gossh.ClientConfig{
		User:            c.name,
		Auth:            []gossh.AuthMethod{gossh.PublicKeys(c.signer)},
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	sess, err := conn.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()

	if err := sess.RequestPty("xterm-256color", 40, 120, gossh.TerminalModes{}); err != nil {
		t.Fatal(err)
	}
	stdin, err := sess.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	var out syncBuffer
	sess.Stdout, sess.Stderr = &out, &out
	if err := sess.Shell(); err != nil {
		t.Fatal(err)
	}

	waitFor(t, &out, "Overview", 15*time.Second)
	io.WriteString(stdin, "\t\t") // Overview -> User Management -> Commit History
	waitFor(t, &out, "add alice notes", 10*time.Second)
	io.WriteString(stdin, "\x11") // ctrl+q

	done := make(chan error, 1)
	go func() { done <- sess.Wait() }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Error("the dashboard did not close after ctrl+q")
	}
	return stripANSI(out.String())
}

// server is a running `gitport start`.
type server struct {
	cmd    *exec.Cmd
	pty    xpty.Pty
	output *syncBuffer
	done   chan error
}

// startServer runs `gitport start` in project inside a pseudo-terminal, as
// its status view needs one: a Unix PTY, or a ConPTY on Windows. The test
// types into it to stop the server.
func startServer(t *testing.T, gitport, project string) *server {
	t.Helper()
	pty, err := xpty.NewPty(100, 30)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(gitport, "start")
	cmd.Dir = project
	cmd.Env = os.Environ()
	if err := pty.Start(cmd); err != nil {
		pty.Close()
		t.Fatal(err)
	}

	out := &syncBuffer{}
	s := &server{cmd: cmd, pty: pty, output: out, done: make(chan error, 1)}

	// Keep reading so the server never blocks on a full terminal, answering
	// the cursor position queries a terminal would
	go func() {
		buf := make([]byte, 32*1024)
		for {
			n, err := pty.Read(buf)
			if n > 0 {
				out.Write(buf[:n])
				if bytes.Contains(buf[:n], []byte("\x1b[6n")) {
					pty.Write([]byte("\x1b[1;1R"))
				}
			}
			if err != nil {
				return
			}
		}
	}()
	go func() { s.done <- xpty.WaitProcess(context.Background(), cmd) }()

	t.Cleanup(func() {
		select {
		case err := <-s.done:
			s.done <- err
		default:
			_ = cmd.Process.Kill()
			<-s.done
		}
		pty.Close()
		if t.Failed() {
			t.Logf("--- gitport start output ---\n%s", stripANSI(out.String()))
		}
	})
	return s
}

// stop types ctrl+c and waits for the server to exit cleanly.
func (s *server) stop(t *testing.T) {
	t.Helper()
	s.pty.Write([]byte("\x03"))
	select {
	case err := <-s.done:
		s.done <- err // leave it for the cleanup
		if err != nil {
			t.Errorf("gitport start exited with %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("gitport start did not stop within 15s of ctrl+c")
	}
}

// waitForPort waits until the server accepts connections, failing early if
// it exits.
func waitForPort(t *testing.T, port string, s *server) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-s.done:
			s.done <- err
			t.Fatalf("gitport start exited before listening (%v)\n%s", err, stripANSI(s.output.String()))
		default:
		}
		if c, err := net.DialTimeout("tcp", "127.0.0.1:"+port, time.Second); err == nil {
			c.Close()
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("server did not listen on %s within 30s\n%s", port, stripANSI(s.output.String()))
}

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	return port
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	writeFileMode(t, path, content, 0644)
}

func writeFileMode(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

// waitFor waits until buf's text, without escape sequences, contains want.
func waitFor(t *testing.T, buf *syncBuffer, want string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if strings.Contains(stripANSI(buf.String()), want) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("no %q within %s\n--- output ---\n%s", want, timeout, stripANSI(buf.String()))
}

// syncBuffer is a bytes.Buffer safe for concurrent writes and reads.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
