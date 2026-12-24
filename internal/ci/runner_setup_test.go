package ci

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// A FLEET JOB USES THE RUNNER'S OWN GO. actions/setup-go makes GOPATH/bin
// under the login's home, which is read-only to a fleet job, and stopped
// seven jobs on 2026-12-24 with "ENOENT: no such file or directory, mkdir
// '/home/ghrunner/go/bin'". So in a job that can land on the fleet, the step
// runs on a hosted machine only.

var (
	jobKey    = regexp.MustCompile(`^  ([A-Za-z0-9_-]+):\s*(?:#.*)?$`)
	stepStart = regexp.MustCompile(`^\s*- `)
	hostedIf  = regexp.MustCompile(`^\s*(?:- )?if:.*runner\.environment == 'github-hosted'`)
)

// hostedRunner reports whether a job's runs-on names only a GitHub machine.
func hostedRunner(runsOn string) bool {
	return regexp.MustCompile(`^(?:ubuntu|macos|windows)-[a-z0-9.-]+$`).MatchString(strings.TrimSpace(runsOn))
}

// unguardedSetupGo names each setup-go step without the hosted guard in a job
// that is not on a GitHub machine by name.
func unguardedSetupGo(name, text string) []string {
	var out []string
	job, runsOn := "", ""
	var step []string
	stepLine := 0
	flush := func() {
		uses, guarded := false, false
		for _, l := range step {
			uses = uses || strings.Contains(l, "uses: actions/setup-go@")
			guarded = guarded || hostedIf.MatchString(l)
		}
		if uses && !guarded && !hostedRunner(runsOn) {
			out = append(out, fmt.Sprintf("%s:%d (job %s)", name, stepLine, job))
		}
		step = nil
	}
	for i, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if m := jobKey.FindStringSubmatch(l); m != nil {
			flush()
			job, runsOn = m[1], ""
			continue
		}
		if v, ok := strings.CutPrefix(l, "    runs-on:"); ok {
			runsOn, _, _ = strings.Cut(v, " #")
		}
		if stepStart.MatchString(l) {
			flush()
			stepLine = i + 1
		}
		step = append(step, l)
	}
	flush()
	return out
}

func TestSetupGoNeverRunsOnTheFleet(t *testing.T) {
	t.Parallel()
	seen := 0
	for name, text := range workflows(t, repoRoot(t)) {
		seen += strings.Count(text, "uses: actions/setup-go@")
		for _, bad := range unguardedSetupGo(name, text) {
			t.Errorf("%s: setup-go without `if: runner.environment == 'github-hosted'` in a job the fleet can take: it writes under the login's read-only home", bad)
		}
	}
	if seen == 0 {
		t.Fatal("no setup-go step found: this gate would pass over nothing")
	}
	const fleet = "jobs:\n  a:\n    runs-on: [self-hosted, linux]\n    steps:\n      - uses: actions/setup-go@x\n        with:\n          cache: false\n"
	if len(unguardedSetupGo("w.yml", fleet)) != 1 {
		t.Error("control: an unguarded fleet step was not named")
	}
	guarded := strings.Replace(fleet, "        with:", "        if: runner.environment == 'github-hosted'\n        with:", 1)
	hosted := strings.Replace(fleet, "[self-hosted, linux]", "ubuntu-24.04", 1)
	for _, text := range []string{guarded, hosted} {
		if bad := unguardedSetupGo("w.yml", text); len(bad) != 0 {
			t.Errorf("control: %v named in\n%s", bad, text)
		}
	}
}

// AN EXACT UBUNTU VERSION COMES FROM A SNAPSHOT. The live archive drops a
// build when the next one is published, so `apt-get install package=version`
// in a workflow works until then and no longer (tools/s390x-toolchain.sh).

var aptExact = regexp.MustCompile(`(?:^|\s)[a-z0-9][a-z0-9.+-]+=[0-9][A-Za-z0-9.+:~-]*(?:\s|\\|$)`)

// livePins names each exact version in an apt-get install command, the lines
// it continues onto included.
func livePins(name, text string) []string {
	var out []string
	in := false
	for i, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		in = in || strings.Contains(l, "apt-get install")
		if in && aptExact.MatchString(l) {
			out = append(out, fmt.Sprintf("%s:%d: %s", name, i+1, strings.TrimSpace(l)))
		}
		in = in && strings.HasSuffix(strings.TrimSpace(l), `\`)
	}
	return out
}

func TestNoWorkflowPinsTheLiveUbuntuArchive(t *testing.T) {
	t.Parallel()
	seen := 0
	for name, text := range workflows(t, repoRoot(t)) {
		seen += strings.Count(text, "apt-get install")
		for _, bad := range livePins(name, text) {
			t.Errorf("%s: an exact version from the live archive is gone at the package's next update; install it from a snapshot (tools/s390x-toolchain.sh)", bad)
		}
	}
	if seen == 0 {
		t.Fatal("no apt-get install found: this gate would pass over nothing")
	}
	const pinned = "sudo apt-get install -y --no-install-recommends \\\n  g++-13=13.3.0-6ubuntu2~24.04.1cross1 \\\n  qemu-user=1:8.2.2+ds-0ubuntu1.18\n"
	if got := livePins("w.yml", pinned); len(got) != 2 {
		t.Errorf("control: named %v, want both pins", got)
	}
	if got := livePins("w.yml", "sudo apt-get install -y libopengl0 libglx0\n"); len(got) != 0 {
		t.Errorf("control: %v named without a pin", got)
	}
}
