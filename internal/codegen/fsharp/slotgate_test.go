package fsharp

import "testing"

// slotGate is a slot's gate. STATUS (foundation, 2026-11-30): the first half is wired
// — the slot must be installed, so every gate fails at base `unimplemented: <slot>` —
// and the second half, the slot's vectors through the F# harness (test/fsharp:
// Suites/Synth.fs for the packet slots' serialize-twin cases, Suites/TableRows.fs for
// the manifest rows), is NOT wired yet: an installed slot fails here naming that, so no
// gate can pass vacuously.
func slotGate(t *testing.T, id string) {
	t.Helper()
	requireInstalled(t, id)
	t.Fatalf("slot %s is installed, but its gate vectors are not wired yet (docs/PORT-FSHARP.md, REMAINING)", id)
}

// slotNegativeControl is a slot's negative control: the same vectors with every
// expected answer mutated (the harness's --sabotage). Not wired yet, as slotGate.
func slotNegativeControl(t *testing.T, id string) {
	t.Helper()
	requireInstalled(t, id)
	t.Fatalf("slot %s is installed, but its negative control is not wired yet (docs/PORT-FSHARP.md, REMAINING)", id)
}

func requireInstalled(t *testing.T, id string) {
	t.Helper()
	s, ok := SlotByID(id)
	if !ok {
		t.Fatalf("no slot %s", id)
	}
	if err := s.Install(NewRegistry()); err != nil {
		t.Fatalf("%v", err)
	}
}
