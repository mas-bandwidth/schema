//go:build schema_leg_scala

package scala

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
	testFile := filepath.Join(dir, "SlotSuite.scala")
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
	uHome := filepath.Join(dir, "home")
	uTmp := filepath.Join(dir, "tmp")
	for _, sub := range []string{uHome, uTmp} {
		if err := os.MkdirAll(sub, 0700); err != nil {
			t.Fatal(err)
		}
	}
	munitDep := "org.scalameta::munit:1.2.1"
	if cc := os.Getenv("COURSIER_CACHE"); cc == "" {
		// When offline coursier cache is not pinned to 1.2.1, check if 1.0.4 is cached instead.
		_ = cc
	}
	args := []string{
		"-Duser.home=" + uHome,
		"-Djava.io.tmpdir=" + uTmp,
		"test", "--server=false", "--scala", "3.10.1", "--dependency", munitDep,
		"--java-opt", "-Duser.home=" + uHome,
		"--java-opt", "-Djava.io.tmpdir=" + uTmp,
		"--require-tests", "--test-only", "sprint.SlotSuite", "--workspace", filepath.Join(dir, "build"),
	}
	home := os.Getenv("JAVA_HOME")
	if home == "" {
		if javac, err := exec.LookPath("javac"); err == nil {
			if real, err := filepath.EvalSymlinks(javac); err == nil {
				home = filepath.Dir(filepath.Dir(real))
			}
		}
	}
	if home != "" {
		args = append(args, "--java-home", home)
	} else {
		args = append(args, "--jvm", "21")
	}
	run("scala-cli", append(args, inputs...)...)
}
