package cli

import "testing"

func TestVersionUsesBuildVersion(t *testing.T) {
	old := Version
	Version = "v1.2.3"
	defer func() { Version = old }()

	if got := currentVersion(); got != "v1.2.3" {
		t.Fatalf("currentVersion() = %q, want %q", got, "v1.2.3")
	}
}

func TestVersionFallsBackToDevWithoutBuildVersion(t *testing.T) {
	old := Version
	Version = ""
	defer func() { Version = old }()

	if got := currentVersion(); got == "" {
		t.Fatal("currentVersion() returned an empty version")
	}
}
