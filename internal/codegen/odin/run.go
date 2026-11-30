package odin

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Run invokes Odin's test runner inside dir, sourcing ~/sdk/env.sh when
// present, with a 60s timeout.
func Run(t *testing.T, dir string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	script := ". \"$HOME/sdk/env.sh\" 2>/dev/null; exec odin \"$@\""
	full := append([]string{"test"}, args...)
	cmd := exec.CommandContext(ctx, "sh", append([]string{"-c", script, "odin"}, full...)...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("odin test in %s: %v\n%s", dir, err, out)
	}
}
