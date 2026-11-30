package haxe_test

// The helpers every Haxe test shares, the foundation's and each card's
// (docs/PORT-HAXE.md, THE CARDS): a card's test file calls these and adds
// nothing here.

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/compiler"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/haxe"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/haxe/haxerun"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// repoRoot is the repository root, two directories above this package.
func repoRoot(t testing.TB) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// loadUnit checks the schema files or directories named, relative to the
// repository root.
func loadUnit(t testing.TB, rel ...string) *ir.Unit {
	t.Helper()
	var args []string
	for _, r := range rel {
		args = append(args, filepath.Join(repoRoot(t), r))
	}
	paths, err := compiler.GatherPaths(args)
	if err != nil {
		t.Fatal(err)
	}
	u, err := compiler.New().Load(paths)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// generate is haxe.Generate that fails the test on a refusal.
func generate(t testing.TB, u *ir.Unit) map[string][]byte {
	t.Helper()
	files, err := haxe.Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// writeTree writes files (slash paths) under dir.
func writeTree(t testing.TB, dir string, files map[string][]byte) {
	t.Helper()
	for name, data := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// runtimeDir writes the runtime (haxe.Runtime, with each patch applied:
// "File.hx" -> old -> new, every old matched exactly once) into a fresh
// directory and returns it, the class path the vector runner compiles with.
func runtimeDir(t testing.TB, patches map[string][2]string) string {
	t.Helper()
	files := haxe.Runtime()
	for file, p := range patches {
		name := haxe.RuntimePackage + "/" + file
		src := string(files[name])
		if n := strings.Count(src, p[0]); n != 1 {
			t.Fatalf("the patch anchor %q matches %d times in %s, want exactly 1", p[0], n, name)
		}
		files[name] = []byte(strings.Replace(src, p[0], p[1], 1))
	}
	dir := t.TempDir()
	writeTree(t, dir, files)
	return dir
}

// VectorRun is one run of the serialize-vector runner (vectors/vectors/Main.hx).
type VectorRun struct {
	Pass    map[string]bool   // vector name -> passed
	Fail    map[string]string // vector name -> why
	Pending map[string]int    // operation -> vectors left pending
	Exit    int
	Out     string
}

var (
	passLine    = regexp.MustCompile(`^pass (\S+)$`)
	failLine    = regexp.MustCompile(`^FAIL (\S+): (.*)$`)
	pendingLine = regexp.MustCompile(`^pending (\S+) (\d+) `)
	summaryLine = regexp.MustCompile(`^summary pass=(\d+) fail=(\d+) pending=(\d+)$`)
)

// runVectors runs the vector runner over the vendored corpus with the
// runtime in rt (runtimeDir) and parses its report. Every stdout line must
// be one of the runner's four shapes, and the summary must agree with them.
func runVectors(t testing.TB, rt string) VectorRun {
	t.Helper()
	pkg, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	corpus := filepath.Join(pkg, "testdata", "serialize-conformance")
	res := haxerun.Exec(t, t.TempDir(), []string{rt, filepath.Join(pkg, "vectors")},
		[]string{"--macro", "include('vectors.ops')"}, "vectors.Main", corpus)
	if res.Stderr != "" {
		t.Fatalf("the vector runner wrote to stderr (exit %d):\n%s", res.Exit, res.Stderr)
	}
	run := VectorRun{Pass: map[string]bool{}, Fail: map[string]string{}, Pending: map[string]int{}, Exit: res.Exit, Out: res.Stdout}
	summary := false
	pending := 0
	for line := range strings.SplitSeq(strings.TrimRight(res.Stdout, "\n"), "\n") {
		switch {
		case passLine.MatchString(line):
			run.Pass[passLine.FindStringSubmatch(line)[1]] = true
		case failLine.MatchString(line):
			m := failLine.FindStringSubmatch(line)
			run.Fail[m[1]] = m[2]
		case pendingLine.MatchString(line):
			m := pendingLine.FindStringSubmatch(line)
			n, _ := strconv.Atoi(m[2])
			run.Pending[m[1]] = n
			pending += n
		case summaryLine.MatchString(line):
			m := summaryLine.FindStringSubmatch(line)
			p, _ := strconv.Atoi(m[1])
			f, _ := strconv.Atoi(m[2])
			n, _ := strconv.Atoi(m[3])
			if p != len(run.Pass) || f != len(run.Fail) || n != pending {
				t.Fatalf("the summary %q disagrees with the lines: %d pass, %d FAIL, %d pending", line, len(run.Pass), len(run.Fail), pending)
			}
			summary = true
		default:
			t.Fatalf("the vector runner printed a line outside its protocol: %q", line)
		}
	}
	if !summary {
		t.Fatalf("the vector runner printed no summary (exit %d):\n%s", res.Exit, res.Stdout)
	}
	if (len(run.Fail) == 0) != (res.Exit == 0) {
		t.Fatalf("the vector runner exited %d with %d failures", res.Exit, len(run.Fail))
	}
	return run
}

// corpusVectors is every vector name of one operation in the vendored corpus.
func corpusVectors(t testing.TB, operation string) []string {
	t.Helper()
	dir := filepath.Join("testdata", "serialize-conformance")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".txt") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for rec := range strings.SplitSeq(string(data), "\n\n") {
			if strings.Contains(rec, "\noperation "+operation+"\n") || strings.HasPrefix(strings.TrimLeft(rec, "\n"), "operation "+operation+"\n") {
				for line := range strings.SplitSeq(rec, "\n") {
					if name, ok := strings.CutPrefix(line, "name "); ok {
						out = append(out, name)
					}
				}
			}
		}
	}
	return out
}

// requireOperationPasses is a card's gate on one operation: the runner has a
// runner for it (not pending), and every vector of it passes.
func requireOperationPasses(t *testing.T, run VectorRun, operation string) {
	t.Helper()
	if n, ok := run.Pending[operation]; ok {
		t.Fatalf("operation %s is still pending (%d vectors): vectors/vectors/ops has no runner for it", operation, n)
	}
	names := corpusVectors(t, operation)
	if len(names) == 0 {
		t.Fatalf("the corpus has no %s vectors: the gate would check nothing", operation)
	}
	for _, name := range names {
		if why, failed := run.Fail[name]; failed {
			t.Errorf("%s: %s", name, why)
		} else if !run.Pass[name] {
			t.Errorf("%s: no answer", name)
		}
	}
}
