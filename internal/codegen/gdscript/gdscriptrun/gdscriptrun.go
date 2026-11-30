// Package gdscriptrun is THE TEST HELPER every GDScript test shares
// (docs/PORT-GDSCRIPT.md, THE HARNESS): it runs one GDScript program headless
// under the pinned Godot, in a project staged in t.TempDir().
//
// The project is the generated files and the runtime beside them (the unit's
// own directory: a module preloads its runtime by a relative path), the
// program as main.gd, and the test's inputs as files under inputs/, which the
// program reads with FileAccess. A program reports on stdout, one line per
// answer; the helper fails the test on a nonzero exit, on a Godot SCRIPT
// ERROR, a parse error or a push_error anywhere on stderr, and on a run past
// its timeout. HOME is a scratch directory, so Godot writes its user data and
// editor settings nowhere but the test's own temp tree; no network is used.
package gdscriptrun

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/internal/testproc"
)

// Version is the pinned Godot release (make/gdscript.mk).
const Version = "4.7.2"

// Timeout bounds one Godot run.
const Timeout = 60 * time.Second

// Godot resolves the pinned engine: $GODOT when it is set, else `godot` on
// PATH. It answers the path, or "" and the reason.
func Godot() (string, string) {
	if p := os.Getenv("GODOT"); p != "" {
		if lp, err := exec.LookPath(p); err == nil {
			return lp, ""
		}
		return "", fmt.Sprintf("$GODOT=%s does not resolve; install Godot %s headless (on the MacBook: . ~/sdk/env.sh)", p, Version)
	}
	if lp, err := exec.LookPath("godot"); err == nil {
		return lp, ""
	}
	return "", fmt.Sprintf("Godot %s does not resolve: set $GODOT (on the MacBook: . ~/sdk/env.sh)", Version)
}

const projectFile = `; staged by internal/codegen/gdscript/gdscriptrun
config_version=5

[application]
config/name="schema-gdscript-probe"
`

// Project stages a Godot project in a fresh t.TempDir(): every file of files
// at its relative path, main as main.gd, and each input under inputs/. It
// answers the project directory.
func Project(t testing.TB, files map[string][]byte, main string, inputs map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	write := func(rel string, data []byte) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("project.godot", []byte(projectFile))
	for rel, data := range files {
		write(rel, data)
	}
	write("main.gd", []byte(main))
	for name, data := range inputs {
		write("inputs/"+name, data)
	}
	return dir
}

// Run stages a project (see [Project]) and runs main.gd headless in it,
// answering stdout. main must `extends SceneTree` and call quit(code).
func Run(t testing.TB, files map[string][]byte, main string, inputs map[string][]byte) []byte {
	t.Helper()
	return RunIn(t, Project(t, files, main, inputs))
}

// RunIn runs <dir>/main.gd headless and answers stdout.
func RunIn(t testing.TB, dir string) []byte {
	t.Helper()
	out, errOut, err := RunRaw(t, dir)
	if err != nil {
		t.Fatalf("gdscriptrun: godot main.gd: %v\nstdout:\n%s\nstderr:\n%s", err, out, errOut)
	}
	if bad := ScriptErrors(errOut); bad != "" {
		t.Fatalf("gdscriptrun: godot reported an error:\n%s\nstdout:\n%s", bad, out)
	}
	return out
}

// RunRaw runs <dir>/main.gd headless and answers stdout, stderr and the
// run's error, failing the test only when Godot does not resolve.
func RunRaw(t testing.TB, dir string) ([]byte, []byte, error) {
	t.Helper()
	godot, why := Godot()
	if godot == "" {
		t.Fatalf("gdscriptrun: %s", why)
	}
	home := filepath.Join(dir, ".home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), Timeout)
	defer cancel()
	cmd := testproc.CommandContext(t, ctx, godot, "--headless", "--no-header", "--path", dir, "--script", "res://main.gd")
	cmd.Dir = dir
	cmd.Env = append(scrubbed(), "HOME="+home, "XDG_DATA_HOME="+home, "XDG_CONFIG_HOME="+home, "XDG_CACHE_HOME="+home)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		err = fmt.Errorf("timed out after %s", Timeout)
	}
	return stdout.Bytes(), stderr.Bytes(), err
}

// ScriptErrors answers the error lines Godot wrote, "" when there are none.
// Godot exits 0 after a script error in a --script run, so the stream, not
// the status, is the verdict.
func ScriptErrors(stderr []byte) string {
	var bad []string
	for line := range strings.SplitSeq(string(stderr), "\n") {
		for _, mark := range []string{"SCRIPT ERROR", "Parse Error", "ERROR:", "USER ERROR"} {
			if strings.Contains(line, mark) {
				bad = append(bad, line)
				break
			}
		}
	}
	return strings.Join(bad, "\n")
}

func scrubbed() []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "HOME", "XDG_DATA_HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME":
			continue
		}
		env = append(env, kv)
	}
	return env
}

// Lines splits a program's stdout into its lines, the trailing newline aside.
func Lines(out []byte) []string {
	s := strings.TrimRight(string(out), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
