//go:build schema_leg_kotlin

package kotlin

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"testing"
)

// runSlotNative compiles the emitted sources and runs the slot's independent
// native test suite. Tests may use corpus paths resolved from the Go package.
func runSlotNative(t *testing.T, sources map[string][]byte, suite string) {
	t.Helper()
	dir := t.TempDir()
	inputs := make([]string, 0, len(sources)+1)
	for name, src := range sources {
		if !filepath.IsLocal(name) {
			t.Fatalf("invalid generated path %q", name)
		}
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, src, 0600); err != nil {
			t.Fatal(err)
		}
		inputs = append(inputs, path)
	}
	sort.Strings(inputs)
	testFile := filepath.Join(dir, "SlotSuite.kt")
	if err := os.WriteFile(testFile, []byte(suite), 0600); err != nil {
		t.Fatal(err)
	}
	inputs = append(inputs, testFile)
	run := func(tool string, args ...string) {
		t.Helper()
		if data, err := exec.Command(tool, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s failed: %v\n%s", tool, err, data)
		}
	}
	compiler, err := exec.LookPath("kotlinc")
	if err != nil {
		t.Fatal(err)
	}
	compiler, err = filepath.EvalSymlinks(compiler)
	if err != nil {
		t.Fatal(err)
	}
	kotlinRoot := filepath.Dir(filepath.Dir(compiler))
	console := os.Getenv("JUNIT_CONSOLE")
	if console == "" {
		cand := filepath.Join(filepath.Dir(kotlinRoot), "junit-6.1.3", "junit-platform-console-standalone-6.1.3.jar")
		if _, err := os.Stat(cand); err == nil {
			console = cand
		}
	}
	lib := filepath.Join(kotlinRoot, "lib", "kotlin-test.jar")
	for _, p := range []string{lib, console} {
		if _, err := os.Stat(p); err != nil {
			t.Fatal(err)
		}
	}
	jar := filepath.Join(dir, "slot.jar")
	cp := lib + string(os.PathListSeparator) + console
	run(compiler, append([]string{"-J-Duser.home=" + dir, "-J-Djava.io.tmpdir=" + dir, "-jvm-target", "21", "-cp", cp, "-include-runtime", "-d", jar}, inputs...)...)
	run("java", "-Duser.home="+dir, "-Djava.io.tmpdir="+dir, "-jar", console, "execute", "--class-path", jar+string(os.PathListSeparator)+lib,
		"--select-class", "sprint.SlotSuite", "--fail-if-no-tests")
}
