package cmd

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	info := func(v string) func() (*debug.BuildInfo, bool) {
		return func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{Main: debug.Module{Version: v}}, true
		}
	}
	none := func() (*debug.BuildInfo, bool) { return nil, false }

	tests := []struct {
		name      string
		buildTime string
		info      func() (*debug.BuildInfo, bool)
		want      string
	}{
		{"set at build time", "1.2.3", info("v9.9.9"), "1.2.3"},
		{"installed with go install", "", info("v1.2.3"), "1.2.3"},
		{"built from a checkout", "", info("(devel)"), "dev"},
		{"no module version", "", info(""), "dev"},
		{"no build information", "", none, "dev"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveVersion(tt.buildTime, tt.info); got != tt.want {
				t.Errorf("resolveVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}
