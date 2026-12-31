package cli

import (
	"runtime/debug"
	"testing"
)

func TestBuildVersion(t *testing.T) {
	module := &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}
	for _, tt := range []struct {
		release string
		info    *debug.BuildInfo
		want    string
	}{
		{"1.3.0", module, "1.3.0"},
		{"", module, "v1.2.3"},
		{"", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, "dev"},
		{"", &debug.BuildInfo{}, "dev"},
		{"", nil, "dev"},
	} {
		if got := buildVersion(tt.release, tt.info); got != tt.want {
			t.Errorf("buildVersion(%q, %v) = %q, want %q", tt.release, tt.info, got, tt.want)
		}
	}
}
