package main

// TOOL STATE STAYS INSIDE THE JOB.
//
// Some compilers keep their working files under the login's home: goose builds
// in ~/.goose, and dart analyze needs ~/.dartServer. A schema runner's home is
// read-only to its jobs, so on 2026-12-24 every `goose build` on the Linux
// fleet stopped with "cannot create the build directory
// /home/ghrunner/.goose/build/prog/..." and every dart analyze on hetzner-1
// with "Creation failed, path = '/home/ghrunner/.dartServer' (OS Error:
// Read-only file system". A writable home would only trade that for state
// that two runners on one host share and no job ever cleans.
//
// Every fleet step already passes through this command, so this is the one
// place that points each of those tools at the job's own temp directory
// (RUNNER_TEMP, which the runner empties). A variable the step has set is
// left alone, and outside a runner nothing is set.

import (
	"fmt"
	"os"
	"path/filepath"
)

// toolStateVars are the variables that move each tool's state, and the
// directory each gets under RUNNER_TEMP/tool-state.
var toolStateVars = []struct{ name, dir string }{
	{"GOOSE_HOME", "goose"},
	{"ANALYZER_STATE_LOCATION_OVERRIDE", "dart"},
}

// toolState returns the variables to add to a step's environment, as
// name, value pairs, given how to look one up.
func toolState(getenv func(string) string) [][2]string {
	temp := getenv("RUNNER_TEMP")
	if temp == "" {
		return nil
	}
	var set [][2]string
	for _, v := range toolStateVars {
		if getenv(v.name) == "" {
			set = append(set, [2]string{v.name, filepath.Join(temp, "tool-state", v.dir)})
		}
	}
	return set
}

// exportToolState puts them in this process's environment, which the command
// inherits.
func exportToolState() error {
	for _, kv := range toolState(os.Getenv) {
		if err := os.Setenv(kv[0], kv[1]); err != nil {
			return fmt.Errorf("set %s: %w", kv[0], err)
		}
	}
	return nil
}
