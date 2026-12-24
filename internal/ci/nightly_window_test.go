package ci

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// THE FLEET'S NIGHTLY WINDOW. The runners' job-started hook (nova-tools,
// nova-ci-rules.sh nightly_deadline) refuses a scheduled job of a workflow
// whose FILE is named nightly when it starts outside 01:00-07:00
// America/New_York. The refusal kills the runner's worker, so GitHub shows a
// job that failed within seconds with no log and no reason: on 2026-12-24 every
// job of ten nightlies whose crons lay between 01:53 and 05:41 UTC ended so.
//
// That window is 06:00-12:00 UTC in winter and 05:00-11:00 UTC in summer, and
// a cron is UTC all year, so a cron holds in both only from 06:00 up to 11:00.
const (
	nightlyWindowOpens  = 6
	nightlyWindowCloses = 11
)

// nightlyFile is the hook's own pattern for the workflows it holds to the
// window; the hook excepts nightly-watch.
var nightlyFile = regexp.MustCompile(`^(?:nightly|nightly-.+|.+-nightly|.+-nightly-.+)\.ya?ml$`)

var cronLine = regexp.MustCompile(`(?m)^\s*- cron:\s*['"]([^'"]*)['"]`)

// outsideNightlyWindow names every cron of a workflow file that the fleet
// would refuse. A cron without one plain minute and hour is named too, since
// it cannot be shown to stay inside.
func outsideNightlyWindow(name, text string) []string {
	if !nightlyFile.MatchString(name) || strings.HasPrefix(name, "nightly-watch.") {
		return nil
	}
	var out []string
	for _, m := range cronLine.FindAllStringSubmatch(text, -1) {
		f := strings.Fields(m[1])
		if len(f) == 5 {
			_, merr := strconv.Atoi(f[0])
			hour, herr := strconv.Atoi(f[1])
			if merr == nil && herr == nil && hour >= nightlyWindowOpens && hour < nightlyWindowCloses {
				continue
			}
		}
		out = append(out, fmt.Sprintf("%s: cron %q", name, m[1]))
	}
	return out
}

func TestNightliesStartInsideTheFleetWindow(t *testing.T) {
	t.Parallel()
	held := 0
	for name, text := range workflows(t, repoRoot(t)) {
		if nightlyFile.MatchString(name) {
			held += len(cronLine.FindAllString(text, -1))
		}
		for _, bad := range outsideNightlyWindow(name, text) {
			t.Errorf("%s starts outside %02d:00-%02d:00 UTC: the fleet's runners kill the job at its start, with no log", bad, nightlyWindowOpens, nightlyWindowCloses)
		}
	}
	if held == 0 {
		t.Fatal("no scheduled nightly workflow found: this gate would pass over nothing")
	}
	for _, c := range []struct {
		name, cron string
		bad        bool
	}{
		{"schema-dart-nightly-fuzz.yml", "17 3 * * *", true},
		{"nightly-conformance.yml", "41 5 * * *", true},
		{"tla-nightly.yml", "0 11 * * *", true},
		{"tla-nightly.yml", "0 */6 * * *", true},
		{"tla-nightly.yml", "59 10 * * *", false},
		{"nightly.yml", "0 6 * * *", false},
		{"schema-name-buildability.yml", "13 2 * * *", false},
	} {
		if got := outsideNightlyWindow(c.name, "    - cron: '"+c.cron+"'\n"); (len(got) > 0) != c.bad {
			t.Errorf("control %s %q: named %v, want refused=%v", c.name, c.cron, got, c.bad)
		}
	}
}
