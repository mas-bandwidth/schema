package odin

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Run invokes Odin's test runner inside dir using odin from PATH, with a 60s
// timeout.
func Run(t *testing.T, dir string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	full := append([]string{"test"}, args...)
	cmd := exec.CommandContext(ctx, "odin", full...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("odin test in %s: %v\n%s", dir, err, out)
	}
}
