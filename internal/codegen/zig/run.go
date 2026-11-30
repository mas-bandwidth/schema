package zig

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Run invokes Zig's test runner inside dir, sourcing ~/sdk/env.sh when
// present (the MacBook toolchain environment), with a 60s timeout and no
// network beyond the process environment it inherits.
func Run(t *testing.T, dir string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	script := ". \"$HOME/sdk/env.sh\" 2>/dev/null; exec zig \"$@\""
	full := append([]string{"test"}, args...)
	cmd := exec.CommandContext(ctx, "sh", append([]string{"-c", script, "zig"}, full...)...)
	cmd.Dir = dir
	if abs, err := filepath.Abs(dir); err == nil {
		_ = abs
	}
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("zig test in %s: %v\n%s", dir, err, out)
	}
}
