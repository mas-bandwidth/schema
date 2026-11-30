//go:build schema_leg_python2

package python2

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestRuntimeSlotStubs proves every pre-wired runtime slot stub compiles and
// runs cleanly under python3: it writes each embedded stub into a fresh
// t.TempDir and runs it as a script. A stub that does not parse or run fails
// the test, so the base wiring never emits a broken module.
func TestRuntimeSlotStubs(t *testing.T) {
	t.Parallel()
	sources := slotRuntimeSources()
	if len(sources) != 36 {
		t.Fatalf("expected 36 runtime slot stubs, got %d", len(sources))
	}
	if _, err := exec.LookPath("python3"); err != nil {
		t.Fatalf("python3 is required for the python2 runtime stub suite: %v", err)
	}
	dir := t.TempDir()
	for name, data := range sources {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		if out, err := exec.Command("python3", path).CombinedOutput(); err != nil {
			t.Fatalf("python3 %s failed: %v\n%s", name, err, out)
		}
	}
}
