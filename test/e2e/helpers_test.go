//go:build e2e

// Package e2e holds end-to-end tests that run GitPort with real git and ssh
// clients. They are excluded from the normal test run by the e2e build tag:
//
//	go test -tags e2e -v ./test/e2e/
//
// TestTwoHostsOnSharedNetwork runs two Linux containers and needs Docker or
// Podman. TestOnThisHost runs on the machine itself, including Windows, and
// needs git and an ssh client.
package e2e

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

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
