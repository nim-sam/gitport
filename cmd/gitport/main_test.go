package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMainExitsNonZeroWhenRunFails(t *testing.T) {
	if os.Getenv("GITPORT_TEST_MAIN") == "1" {
		os.Args = []string{"gitport", "not-a-command"}
		main()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestMainExitsNonZeroWhenRunFails")
	cmd.Env = append(os.Environ(), "GITPORT_TEST_MAIN=1")
	output, err := cmd.CombinedOutput()

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("main error = %v, want exit status 1\n%s", err, output)
	}
	if exitErr.ExitCode() != 1 {
		t.Fatalf("main exit status = %d, want 1\n%s", exitErr.ExitCode(), output)
	}
	if count := strings.Count(string(output), "error:"); count != 1 {
		t.Fatalf("error message count = %d, want 1\n%s", count, output)
	}
}
