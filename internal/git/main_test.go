package git

import (
	"os"
	"testing"
)

// TestMain isolates every git command these tests run from the developer's
// global and system git configuration, so that settings such as commit signing
// or global hooks cannot change or break a test.
func TestMain(m *testing.M) {
	os.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	os.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	os.Setenv("GIT_TERMINAL_PROMPT", "0")
	os.Exit(m.Run())
}
