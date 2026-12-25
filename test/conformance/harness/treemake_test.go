package main

import (
	"os/exec"
	"sync"
)

// treeMakeMu holds one make at a time in the checkout. Every driver build may
// relink bin/schema first, and two at once run it while the other writes it:
// "./bin/schema: Text file busy" (ci-full, 2026-12-24).
var treeMakeMu sync.Mutex

// makeInTree runs a make that builds in the checkout itself.
func makeInTree(cmd *exec.Cmd) ([]byte, error) {
	treeMakeMu.Lock()
	defer treeMakeMu.Unlock()
	return cmd.CombinedOutput()
}
