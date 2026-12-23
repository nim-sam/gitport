//go:build e2e

// Package e2e holds end-to-end tests that run GitPort across real network
// hosts. They are excluded from the normal test run by the e2e build tag:
//
//	go test -tags e2e -v ./test/e2e/
//
// The tests need Docker or Podman (override with GITPORT_E2E_ENGINE) and
// network access the first time, to pull the base image.
package e2e

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	// port is the ssh port the GitPort server listens on inside its host.
	port = "2222"

	// repoPath is where each host keeps its working copy of the project.
	repoPath = "/work/project"
)

// TestTwoHostsOnSharedNetwork simulates two machines on the same LAN with two
// containers on a private network:
//
//   - alpha hosts the project and runs `gitport start` in it (account: alice,
//     Owner), and uses the server through the `gitport` remote like `gitport
//     init` sets up.
//   - bravo is a second machine (account: bob, ReadWrite) that reaches the
//     server only over the network, by alpha's IP address.
//
// Both hosts clone or pull, push, receive each other's changes, and open the
// SSH dashboard. An unregistered key must be turned away.
func TestTwoHostsOnSharedNetwork(t *testing.T) {
	if testing.Short() {
		t.Skip("end-to-end test skipped in -short mode")
	}
	engine := containerEngine(t)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	image := "gitport-e2e:" + suffix
	network := "gitport-e2e-" + suffix

	buildImage(t, engine, image)
	t.Cleanup(func() { _ = exec.Command(engine, "rmi", "-f", image).Run() })

	mustRun(t, engine, "network", "create", network)
	t.Cleanup(func() { _ = exec.Command(engine, "network", "rm", "-f", network).Run() })

	alpha := startHost(t, engine, image, network, "alpha", suffix)
	bravo := startHost(t, engine, image, network, "bravo", suffix)

	for _, h := range []host{alpha, bravo} {
		h.setupIdentity()
	}

	// alpha: an existing project with history, initialized as a GitPort server
	// with both machines' keys registered.
	alpha.sh(`mkdir -p ` + repoPath + ` && cd ` + repoPath + ` &&
		git init -q -b main &&
		echo "# project" > README.md &&
		git add README.md && git commit -q -m "initial commit"`)

	bravoKey := strings.TrimSpace(bravo.sh(`cat ~/.ssh/id_ed25519.pub`))
	alpha.sh(fmt.Sprintf(`printf '%%s\n' %q > /tmp/bob.pub`, bravoKey))
	alpha.sh(`seed -root ` + repoPath + ` -name alpha -port ` + port + ` \
		-user 'alice|owner|/root/.ssh/id_ed25519.pub' \
		-user 'bob|readwrite|/tmp/bob.pub'`)

	// The server runs under its inline status TUI, so it gets a terminal.
	mustRun(t, engine, "exec", "-dit", alpha.container,
		"bash", "-c", "cd "+repoPath+" && exec gitport start")

	alphaIP := strings.TrimSpace(mustRun(t, engine, "inspect", "-f",
		fmt.Sprintf(`{{(index .NetworkSettings.Networks %q).IPAddress}}`, network), alpha.container))
	if alphaIP == "" {
		t.Fatal("could not determine alpha's IP address")
	}
	url := fmt.Sprintf("ssh://git@%s:%s/project.git", alphaIP, port)
	t.Logf("server reachable at %s", url)

	waitForServer(t, bravo, alphaIP)

	// alpha talks to its own server over the network, through its LAN address.
	alpha.sh(`git -C ` + repoPath + ` remote add gitport ` + url)

	step(t, "bravo clones over the network", func(t *testing.T) {
		bravo.sh(`git clone -q ` + url + ` ` + repoPath)
		assertEqual(t, "bravo's cloned head", bravo.lastSubject(), "initial commit")
	})

	step(t, "bravo pushes", func(t *testing.T) {
		bravo.sh(`cd ` + repoPath + ` &&
			echo "notes from bravo" > bravo.txt &&
			git add bravo.txt && git commit -q -m "add bravo notes" &&
			git push -q origin main`)
	})

	step(t, "alpha pulls bravo's push", func(t *testing.T) {
		alpha.sh(`cd ` + repoPath + ` && git pull -q --ff-only gitport main && test -f bravo.txt`)
		assertEqual(t, "alpha's head", alpha.lastSubject(), "add bravo notes")
	})

	step(t, "alpha pushes", func(t *testing.T) {
		alpha.sh(`cd ` + repoPath + ` &&
			echo "notes from alpha" > alpha.txt &&
			git add alpha.txt && git commit -q -m "add alpha notes" &&
			git push -q gitport main`)
	})

	step(t, "bravo pulls alpha's push", func(t *testing.T) {
		bravo.sh(`cd ` + repoPath + ` && git pull -q --ff-only && test -f alpha.txt`)
		assertEqual(t, "bravo's head", bravo.lastSubject(), "add alpha notes")
	})

	for _, h := range []host{alpha, bravo} {
		step(t, h.name+" opens the ssh dashboard", func(t *testing.T) {
			screen := h.dashboard(alphaIP)
			for _, want := range []string{
				"Overview", "Commit History", // navigator tabs
				"Settings",                   // overview: server settings panel
				"add alpha notes",            // commit history tab: newest commit
			} {
				if !strings.Contains(screen, want) {
					t.Errorf("dashboard output is missing %q\n--- output ---\n%s", want, screen)
				}
			}
		})
	}

	step(t, "unregistered key is rejected", func(t *testing.T) {
		// -F /dev/null drops ~/.ssh/config, which would otherwise also offer
		// bob's registered key alongside the stranger's.
		sshCmd := `ssh -F /dev/null -i /tmp/stranger -o IdentitiesOnly=yes ` +
			`-o StrictHostKeyChecking=accept-new -o BatchMode=yes`
		bravo.sh(`ssh-keygen -q -t ed25519 -N "" -f /tmp/stranger`)

		out, err := bravo.shErr(`GIT_SSH_COMMAND="` + sshCmd + `" git clone -q ` + url + ` /tmp/stranger-clone`)
		if err == nil {
			t.Fatalf("clone with an unregistered key succeeded:\n%s", out)
		}

		// The same key must not reach the dashboard either.
		out, err = bravo.shErr(sshCmd + ` -tt -p ` + port + ` ` + alphaIP + ` true`)
		if err == nil {
			t.Fatalf("ssh session with an unregistered key succeeded:\n%s", out)
		}
		if !strings.Contains(out, "Permission denied") {
			t.Errorf("expected an authentication failure, got:\n%s", out)
		}
	})
}

// host is one simulated machine on the network.
type host struct {
	t         *testing.T
	engine    string
	name      string
	container string
}

func startHost(t *testing.T, engine, image, network, name, suffix string) host {
	t.Helper()
	container := "gitport-e2e-" + name + "-" + suffix
	mustRun(t, engine, "run", "-d", "--name", container, "--hostname", name, "--network", network, image)
	t.Cleanup(func() { _ = exec.Command(engine, "rm", "-f", container).Run() })
	return host{t: t, engine: engine, name: name, container: container}
}

// setupIdentity gives the host a git identity, an ssh key, and an ssh client
// config suited to an unattended run.
func (h host) setupIdentity() {
	h.sh(`git config --global user.name "` + h.name + `" &&
		git config --global user.email "` + h.name + `@example.com" &&
		git config --global init.defaultBranch main &&
		mkdir -p ~/.ssh && chmod 700 ~/.ssh &&
		ssh-keygen -q -t ed25519 -N "" -f ~/.ssh/id_ed25519 &&
		cat > ~/.ssh/config <<'EOF'
Host *
  IdentityFile ~/.ssh/id_ed25519
  IdentitiesOnly yes
  StrictHostKeyChecking accept-new
  BatchMode yes
  ConnectTimeout 5
EOF`)
}

// sh runs a bash script on the host and fails the test if it errors.
func (h host) sh(script string) string {
	h.t.Helper()
	out, err := h.shErr(script)
	if err != nil {
		h.t.Fatalf("[%s] %v\n--- script ---\n%s\n--- output ---\n%s", h.name, err, script, out)
	}
	return out
}

func (h host) shErr(script string) (string, error) {
	out, err := exec.Command(h.engine, "exec", h.container, "bash", "-c", script).CombinedOutput()
	return string(out), err
}

func (h host) lastSubject() string {
	h.t.Helper()
	return strings.TrimSpace(h.sh(`git -C ` + repoPath + ` log -1 --format=%s`))
}

// dashboard opens an interactive ssh session to the server, waits for the
// dashboard to draw, tabs over to the Commit History tab, and quits with
// ctrl+q. It returns everything the session printed with terminal escape
// sequences removed.
//
// `script` gives ssh a real local terminal sized 120x40, which ssh forwards to
// the server; without one the session falls back to 80x24, too small for the
// panels to show their content.
func (h host) dashboard(serverIP string) string {
	h.t.Helper()
	session := `stty cols 120 rows 40; exec ssh -tt -p ` + port + ` ` + serverIP
	out := h.sh(`(sleep 3; printf '\t'; sleep 1; printf '\t'; sleep 2; printf '\021') |
		timeout 30 script -qec '` + session + `' /dev/null 2>&1`)
	return stripANSI(out)
}

// waitForServer polls from client until the server's ssh port answers.
func waitForServer(t *testing.T, client host, serverIP string) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		out, _ := client.shErr(`ssh-keyscan -T 2 -p ` + port + ` ` + serverIP + ` 2>/dev/null`)
		if strings.TrimSpace(out) != "" {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatalf("server at %s:%s did not come up within 30s", serverIP, port)
}

// buildImage cross-compiles gitport and the seed tool for Linux and bakes them
// into the host image.
func buildImage(t *testing.T, engine, image string) {
	t.Helper()
	root := moduleRoot(t)
	ctx := t.TempDir()

	for bin, pkg := range map[string]string{"gitport": "./cmd/gitport", "seed": "./test/e2e/seed"} {
		cmd := exec.Command("go", "build", "-o", filepath.Join(ctx, bin), pkg)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+runtime.GOARCH)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("building %s: %v\n%s", bin, err, out)
		}
	}

	dockerfile, err := os.ReadFile(filepath.Join(root, "test", "e2e", "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ctx, "Dockerfile"), dockerfile, 0644); err != nil {
		t.Fatal(err)
	}

	mustRun(t, engine, "build", "-q", "-t", image, ctx)
}

// containerEngine picks GITPORT_E2E_ENGINE, else docker, else podman, and
// skips the test when none is usable.
func containerEngine(t *testing.T) string {
	t.Helper()
	candidates := []string{"docker", "podman"}
	if e := os.Getenv("GITPORT_E2E_ENGINE"); e != "" {
		candidates = []string{e}
	}
	for _, e := range candidates {
		if _, err := exec.LookPath(e); err != nil {
			continue
		}
		if err := exec.Command(e, "info").Run(); err == nil {
			return e
		}
	}
	t.Skipf("no usable container engine among %v", candidates)
	return ""
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil || strings.TrimSpace(string(out)) == "" {
		t.Fatalf("could not locate go.mod: %v", err)
	}
	return filepath.Dir(strings.TrimSpace(string(out)))
}

func mustRun(t *testing.T, name string, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s %s: %v\n%s%s", name, strings.Join(args, " "), err, stdout.String(), stderr.String())
	}
	return stdout.String()
}

// step runs fn as a subtest and stops the whole test if it fails, since every
// step builds on the state the previous ones left behind.
func step(t *testing.T, name string, fn func(t *testing.T)) {
	t.Helper()
	if !t.Run(name, fn) {
		t.FailNow()
	}
}

func assertEqual(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %q, want %q", what, got, want)
	}
}

// ansiPattern matches CSI and OSC terminal escape sequences.
var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b[()][0-9A-Za-z]|\x1b[=>]`)

func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}
