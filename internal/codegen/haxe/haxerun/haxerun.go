// Package haxerun is the Haxe leg's test helper (docs/PORT-HAXE.md, THE
// HARNESS): it runs one Haxe program under the eval interpreter
// (`haxe --run`, no runtime beyond the compiler) with the class paths a test
// names, and returns what it printed.
//
// THE GATE RUNS ON EVAL. No HashLink, no hxcpp and no Neko are installed with
// the pinned compiler, and eval needs none: it is the compiler's own
// interpreter, its Int is 32 bits and wraps, and its haxe.Int64 is the
// standard library's, so it holds the same integer rules as the static
// targets a game ships on (HashLink, C++). docs/PORT-HAXE.md, INT AND INT64,
// says what eval does not prove about the JavaScript and Python targets.
package haxerun

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/slowtest"
	"github.com/mas-bandwidth/schema/v3/internal/testproc"
)

// Version is the pinned compiler (the MacBook's ~/sdk/haxe-4.3.7).
const Version = "4.3.7"

// Compiler resolves the compiler: $HAXE when set (make exports it), else
// haxe on PATH. It answers the binary and the standard library the binary
// ships beside it: $HAXE_STD_PATH when set, else <real dir of haxe>/std. A
// haxe reached through a symlink (~/sdk/bin/haxe) does not find its std on
// its own, so the helper hands it HAXE_STD_PATH every time.
func Compiler() (haxe, std string, err error) {
	name := os.Getenv("HAXE")
	if name == "" {
		name = "haxe"
	}
	haxe, err = exec.LookPath(name)
	if err != nil {
		return "", "", fmt.Errorf("%s does not resolve: %v", name, err)
	}
	std = os.Getenv("HAXE_STD_PATH")
	if std == "" {
		real, rerr := filepath.EvalSymlinks(haxe)
		if rerr != nil {
			return "", "", rerr
		}
		std = filepath.Join(filepath.Dir(real), "std")
	}
	if _, serr := os.Stat(filepath.Join(std, "StdTypes.hx")); serr != nil {
		return "", "", fmt.Errorf("the Haxe standard library is not at %s (set HAXE_STD_PATH)", std)
	}
	return haxe, std, nil
}

// Require skips the calling test unless the slow half is enabled
// (internal/slowtest), then resolves the compiler, failing the test by name
// when it does not resolve: a run that is supposed to happen never silently
// skips.
func Require(t testing.TB) (haxe, std string) {
	t.Helper()
	slowtest.Gate(t, "the Haxe compiler (eval)")
	haxe, std, err := Compiler()
	if err != nil {
		t.Fatalf("the Haxe compiler does not resolve (%v); install Haxe %s and put it on PATH or point HAXE at it (docs/PORT-HAXE.md, THE HARNESS)", err, Version)
	}
	return haxe, std
}

// Result is one run: what it printed and how it exited.
type Result struct {
	Stdout, Stderr string
	Exit           int
}

// Exec runs `haxe <cp...> <extra...> --run <main> <args...>` in dir and
// returns the result whatever the exit status; a compiler that cannot be
// started fails the test.
func Exec(t testing.TB, dir string, classPaths []string, extra []string, main string, args ...string) Result {
	t.Helper()
	haxe, std := Require(t)
	var argv []string
	for _, cp := range classPaths {
		argv = append(argv, "-cp", cp)
	}
	argv = append(argv, extra...)
	argv = append(argv, "--run", main)
	argv = append(argv, args...)
	cmd := testproc.Command(t, haxe, argv...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HAXE_STD_PATH="+std)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	res := Result{Stdout: stdout.String(), Stderr: stderr.String()}
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			res.Exit = ee.ExitCode()
		} else {
			t.Fatalf("haxe %s: %v", strings.Join(argv, " "), err)
		}
	}
	return res
}

// Run is Exec that requires a clean run: exit 0 and nothing on stderr (a
// compiler warning is a failure here, as a driver's stray line is).
func Run(t testing.TB, dir string, classPaths []string, extra []string, main string, args ...string) string {
	t.Helper()
	res := Exec(t, dir, classPaths, extra, main, args...)
	if res.Exit != 0 || res.Stderr != "" {
		t.Fatalf("haxe --run %s in %s: exit %d\nstderr:\n%s\nstdout:\n%s", main, dir, res.Exit, res.Stderr, res.Stdout)
	}
	return res.Stdout
}
