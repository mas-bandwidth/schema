// Package fsharprun builds and runs the F# leg's conformance harness
// (test/fsharp, docs/PORT-FSHARP.md, THE HARNESS) against a generated unit,
// under the pinned .NET SDK. It is the runner every fsharp gate stands on:
// the foundation's serialize-vectors proof and each slot's gate
// (slotgate_test.go) build one request and read the SUITE verdicts.
//
// The leg's own gate runs this directly — `go test ./internal/codegen/fsharp`
// — so Run does not skip for want of SCHEMA_SLOW: the card's done-when is that
// gate, and it must actually build and run the harness (docs/PORT-FSHARP.md,
// REMAINING 1(d)). The .NET SDK is pinned (make/fsharp.mk exports DOTNET once
// the build lands; until then `dotnet` on PATH, or $DOTNET, is the pin).
//
// THE STANDARD the card fixes (docs/PORT-FSHARP.md): the pinned `dotnet` 10
// SDK, built inside t.TempDir() with a 60 s bound, zero network (the restore
// resolves only the SDK's framework packs and the local serialize.cs project
// reference; the NuGet audit is off so no vulnerability feed is contacted),
// and warnings as errors (the harness's Conformance.fsproj and serialize.cs
// shim both set TreatWarningsAsErrors).
package fsharprun

import (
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

// Bound is the wall-clock bound one build+run may take.
const Bound = 60 * time.Second

// Request is one run of the harness: the generated unit (GenerateRegistry's
// output), and which suites and corpora it selects.
type Request struct {
	// Generated is one unit's generated files, keyed by their output path
	// ("Wire.fs", "CompileOrder.props", "runtime/SchemaRuntime.fs", ...).
	Generated map[string][]byte
	// Suites is --suites (a comma list); "" runs every suite the assembly holds.
	Suites string
	// Synth is the --synth cases file's content; "" runs no synth cases.
	Synth string
	// Rows is the --rows selection (a comma list of manifest row names).
	Rows string
	// Scaffold is the --scaffold selection (the codecs a slot gate stands on).
	Scaffold []string
	// Sabotage is --sabotage: the negative control mutates every expectation.
	Sabotage bool
	// Verbose is --verbose.
	Verbose bool
}

// Result is one run's output and exit code.
type Result struct {
	Output string
	Code   int
}

// Run stages test/fsharp into a fresh temp dir, writes the generated unit,
// builds the harness and runs it, and returns its combined output and exit
// code. A build failure is fatal (there is no verdict to read); a nonzero
// harness exit is handed back for the caller to read, as a negative control
// needs.
func Run(t testing.TB, req Request) Result {
	t.Helper()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	serialize, err := serializeRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	dotnet, err := dotnet()
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	stage(t, filepath.Join(root, "test", "fsharp"), dir)

	unit := filepath.Join(dir, "generated", "unit")
	for name, data := range req.Generated {
		write(t, filepath.Join(unit, filepath.FromSlash(name)), data)
	}
	var synth string
	if req.Synth != "" {
		synth = filepath.Join(dir, "synth.txt")
		write(t, synth, []byte(req.Synth))
	}

	build := testproc.CommandContext(t, timeout(t), dotnet, "build",
		"-p:UseSharedCompilation=false",
		"-p:NuGetAudit=false",
		"-p:GeneratedDir="+filepath.Join(dir, "generated"),
		"-p:SerializeCs="+serialize,
	)
	build.Dir = dir
	build.Env = dotnetEnv(t)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("dotnet build failed: %v\n%s", err, out)
	}

	args := []string{"bin/Debug/net10.0/schemafsharp.dll",
		"--repo", root,
		"--serialize", serialize,
		"--generated", filepath.Join(dir, "generated"),
	}
	if req.Suites != "" {
		args = append(args, "--suites", req.Suites)
	}
	if synth != "" {
		args = append(args, "--synth", synth)
	}
	if req.Rows != "" {
		args = append(args, "--rows", req.Rows)
	}
	if len(req.Scaffold) > 0 {
		args = append(args, "--scaffold", strings.Join(req.Scaffold, ","))
	}
	if req.Sabotage {
		args = append(args, "--sabotage")
	}
	if req.Verbose {
		args = append(args, "--verbose")
	}
	run := testproc.CommandContext(t, timeout(t), dotnet, args...)
	run.Dir = dir
	run.Env = dotnetEnv(t)
	out, err := run.CombinedOutput()
	code := 0
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else {
			code = 1
		}
	}
	return Result{Output: string(out), Code: code}
}

// PassFail is the "pass=<n> fail=<n>" of the SUITE line name in out.
func PassFail(t testing.TB, out, suite string) (pass, fail int) {
	t.Helper()
	line := suiteLine(out, suite)
	var p, f int
	if _, err := fmt.Sscanf(line, "SUITE %s pass=%d fail=%d", &suite, &p, &f); err != nil {
		t.Fatalf("no SUITE %s line in harness output:\n%s", suite, out)
	}
	return p, f
}

func suiteLine(out, suite string) string {
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "SUITE "+suite+" ") {
			return line
		}
	}
	return ""
}

func timeout(t testing.TB) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), Bound)
	t.Cleanup(cancel)
	return ctx
}

func repoRoot() (string, error) {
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
			return "", fmt.Errorf("no go.mod above the working directory")
		}
		dir = parent
	}
}

// serializeRoot resolves the serialize.cs checkout: $SERIALIZE_CS, else the
// sibling staged beside the repository (the one make deps stages).
func serializeRoot(root string) (string, error) {
	if p := os.Getenv("SERIALIZE_CS"); p != "" {
		return p, nil
	}
	p := filepath.Join(root, "..", "serialize.cs")
	if _, err := os.Stat(filepath.Join(p, "src", "Serialize.cs")); err != nil {
		return "", fmt.Errorf("serialize.cs is not staged beside the repository (%s/src/Serialize.cs): run make deps, or set SERIALIZE_CS", p)
	}
	return p, nil
}

func dotnet() (string, error) {
	if p := os.Getenv("DOTNET"); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	p, err := exec.LookPath("dotnet")
	if err != nil {
		return "", fmt.Errorf("dotnet not found on PATH (the .NET 10 SDK is the pin; set DOTNET)")
	}
	return p, nil
}

// dotnetEnv isolates the build and run from the user's .NET state and disables
// the CLI niceties the card's standard names.
func dotnetEnv(t testing.TB) []string {
	home := t.TempDir()
	var env []string
	for _, e := range os.Environ() {
		k, _, _ := strings.Cut(e, "=")
		switch {
		case strings.HasPrefix(k, "DOTNET_"),
			strings.HasPrefix(k, "NUGET_"),
			k == "HOME":
			continue
		}
		env = append(env, e)
	}
	return append(env,
		"DOTNET_NOLOGO=1",
		"DOTNET_SKIP_FIRST_TIME_EXPERIENCE=1",
		"DOTNET_CLI_DO_NOT_USE_MSBUILD_SERVER=1",
		"DOTNET_CLI_TELEMETRY_OPTOUT=1",
		"DOTNET_CLI_HOME="+home,
		"HOME="+home,
		"NUGET_PACKAGES="+filepath.Join(home, "nuget"),
	)
}

func stage(t testing.TB, src, dst string) {
	t.Helper()
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		s, d := filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())
		if e.IsDir() {
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
			stage(t, s, d)
			continue
		}
		data, err := os.ReadFile(s)
		if err != nil {
			t.Fatal(err)
		}
		write(t, d, data)
	}
}

func write(t testing.TB, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
