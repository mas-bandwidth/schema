package zig

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Run invokes Zig's test runner inside dir using zig from PATH, with a 60s
// timeout and no network beyond the process environment it inherits.
func Run(t *testing.T, dir string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	full := append([]string{"test"}, args...)
	cmd := exec.CommandContext(ctx, "zig", full...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("zig test in %s: %v\n%s", dir, err, out)
	}
}
