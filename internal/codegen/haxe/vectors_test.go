package haxe_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// foundationOperations are the serialize operations the foundation's runtime
// carries (docs/PORT-HAXE.md, THE RUNTIME LAYOUT); every other operation is
// a card's.
var foundationOperations = []string{"bits", "bool", "align", "int", "int64", "float", "double", "bytes", "end"}

// TestHaxeSerializeVectors runs the vendored serialize conformance corpus
// through the runtime under eval: nothing fails, every operation the
// foundation carries passes whole, and what is left is PENDING by operation,
// named, and never credited.
func TestHaxeSerializeVectors(t *testing.T) {
	run := runVectors(t, runtimeDir(t, nil))
	for name, why := range run.Fail {
		t.Errorf("FAIL %s: %s", name, why)
	}
	for _, op := range foundationOperations {
		requireOperationPasses(t, run, op)
	}
	t.Logf("pass %d, pending %v", len(run.Pass), run.Pending)
}

// TestHaxeSerializeVectorsNegativeControl deletes the ranged read's span
// check from ReadStream (the ranged-range control of serialize's
// conformance-controls) and requires the corpus to catch it: the
// offset-past-the-span vectors fail, by name, and a vector no range touches
// still passes, so the red is the rule's and not the harness's.
func TestHaxeSerializeVectorsNegativeControl(t *testing.T) {
	rt := runtimeDir(t, map[string][2]string{
		"ReadStream.hx": {"if (Wire.ult((max - min) | 0, offset)) {", "if (false) {"},
	})
	run := runVectors(t, rt)
	for _, name := range []string{"int-range-0-8-refuse-offset-one-past-the-span", "int-range-0-2-refuse-offset-three"} {
		if _, failed := run.Fail[name]; !failed {
			t.Errorf("%s did not fail with the span check deleted", name)
		}
	}
	if !run.Pass["bits-1-one"] {
		t.Errorf("bits-1-one failed under a sabotage that does not touch it: %s", run.Fail["bits-1-one"])
	}
	if run.Exit == 0 {
		t.Errorf("the runner exited 0 with the span check deleted")
	}
}

// TestHaxeVendoredVectorsMatchThePin holds the vendored corpus to the
// serialize pin the rest of the build reads (SIBLINGS).
func TestHaxeVendoredVectorsMatchThePin(t *testing.T) {
	t.Parallel()
	siblings, err := os.ReadFile(filepath.Join(repoRoot(t), "SIBLINGS"))
	if err != nil {
		t.Fatal(err)
	}
	var tag, commit string
	for line := range strings.SplitSeq(string(siblings), "\n") {
		f := strings.Fields(line)
		if len(f) == 4 && f[0] == "../serialize" {
			tag, commit = f[2], f[3]
		}
	}
	if commit == "" {
		t.Fatal("SIBLINGS names no ../serialize row")
	}
	vendored, err := os.ReadFile(filepath.Join("testdata", "serialize-conformance", "VENDORED"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(vendored), "tag "+tag) || !strings.Contains(string(vendored), commit) {
		t.Fatalf("testdata/serialize-conformance/VENDORED does not name the pin %s (%s); re-copy conformance/ from that tag", tag, commit)
	}
}
