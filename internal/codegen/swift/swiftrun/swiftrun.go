// Package swiftrun runs the Swift leg's toolchain for the Swift foundation's
// Go tests (docs/PORT-SWIFT.md, THE HARNESS). It is a TEST HELPER: it writes a
// probe's files into the test's own directory, compiles them with swiftc (or
// builds the package with `swift build`), runs the result and hands back the
// streams. No network and no sleeps: the toolchain reads files in dir and
// writes to stdout.
//
// The toolchain is resolved from PATH and never skips when it is present: a
// leg that skips is a gate with no blade (issue #599). A missing toolchain
// FAILS the test by name.
package swiftrun

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/internal/testproc"
)

// timeout bounds every child: a compile or a run that does not answer in 60s
// fails its own test by name.
const timeout = 60 * time.Second

// Swift returns the swift driver from PATH, or fails t.
func Swift(t testing.TB) string {
	t.Helper()
	return lookup(t, "swift")
}

// Swiftc returns the swiftc compiler from PATH, or fails t.
func Swiftc(t testing.TB) string {
	t.Helper()
	return lookup(t, "swiftc")
}

func lookup(t testing.TB, name string) string {
	t.Helper()
	p, err := exec.LookPath(name)
	if err != nil {
		t.Fatalf("%s is not on PATH (%v): the Swift leg runs the toolchain and never skips when it is present", name, err)
	}
	return p
}

// RepoRoot walks up from the working directory to the directory holding the
// module's go.mod.
func RepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errNoGoMod
		}
		dir = parent
	}
}

var errNoGoMod = &goModErr{}

type goModErr struct{}

func (goModErr) Error() string { return "no go.mod above the working directory" }

// Write writes each input as the file dir/<name>, creating parents.
func Write(t testing.TB, dir string, inputs map[string][]byte) {
	t.Helper()
	for name, data := range inputs {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// Run writes the inputs into dir, compiles the named .swift sources (which
// must include main.swift) into dir/runner with swiftc, and runs it. A nonzero
// exit fails t with both streams.
func Run(t testing.TB, dir string, inputs map[string][]byte, sources []string) []byte {
	t.Helper()
	stdout, stderr, err := Try(t, dir, inputs, sources)
	if err != nil {
		t.Fatalf("swift probe failed: %v\nstderr:\n%s\nstdout:\n%s", err, stderr, stdout)
	}
	return []byte(stdout)
}

// Try is Run for a probe that is EXPECTED to fail: a negative control
// sabotages what the probe reads and requires it to go red, so the failure is
// handed back with both streams.
func Try(t testing.TB, dir string, inputs map[string][]byte, sources []string) (stdout, stderr string, err error) {
	t.Helper()
	Write(t, dir, inputs)
	bin := filepath.Join(dir, "runner")
	args := append([]string{"-o", bin}, sources...)
	if stdout, stderr, cerr := command(t, dir, Swiftc(t), args...); cerr != nil {
		return stdout, stderr, cerr
	}
	return command(t, dir, bin)
}

// Build runs `swift build` in dir — a valid Swift 6 package — with the sandbox
// off and the scratch path inside dir, so no user-level cache or network is
// touched. It returns the combined output and any error.
func Build(t testing.TB, dir string, inputs map[string][]byte) (string, error) {
	t.Helper()
	Write(t, dir, inputs)
	stdout, stderr, err := command(t, dir, Swift(t), "build", "--disable-sandbox", "--scratch-path", filepath.Join(dir, ".build"))
	return stdout + stderr, err
}

func command(t testing.TB, dir, name string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	cmd := testproc.CommandContext(t, ctx, name, args...)
	cmd.Dir = dir
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	return out.String(), errb.String(), err
}
