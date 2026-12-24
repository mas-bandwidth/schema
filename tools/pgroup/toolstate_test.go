package main

import (
	"path/filepath"
	"slices"
	"testing"
)

// TestToolStateStaysInsideTheJob holds the two tools that write under the
// login's home to the job's own temp directory: a runner's home is read-only.
func TestToolStateStaysInsideTheJob(t *testing.T) {
	t.Parallel()
	temp := filepath.Join("runner", "_temp")
	goose := [2]string{"GOOSE_HOME", filepath.Join(temp, "tool-state", "goose")}
	dart := [2]string{"ANALYZER_STATE_LOCATION_OVERRIDE", filepath.Join(temp, "tool-state", "dart")}
	for _, c := range []struct {
		name string
		env  map[string]string
		want [][2]string
	}{
		{"on a runner both move", map[string]string{"RUNNER_TEMP": temp}, [][2]string{goose, dart}},
		{"a step's own choice stands", map[string]string{"RUNNER_TEMP": temp, "GOOSE_HOME": "mine"}, [][2]string{dart}},
		{"a workstation is untouched", nil, nil},
	} {
		got := toolState(func(name string) string { return c.env[name] })
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
