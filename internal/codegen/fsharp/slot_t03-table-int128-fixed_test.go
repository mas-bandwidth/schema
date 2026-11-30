package fsharp

import "testing"

// TestSlot_FSharp_T03TableInt128Fixed is slot t03-table-int128-fixed's gate: the slot is installed and its
// vectors (slotSpecs["t03-table-int128-fixed"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t03-table-int128-fixed`.
func TestSlot_FSharp_T03TableInt128Fixed(t *testing.T) {
	slotGate(t, "t03-table-int128-fixed")
}

// TestSlot_FSharp_T03TableInt128FixedNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t03-table-int128-fixed`.
func TestSlot_FSharp_T03TableInt128FixedNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t03-table-int128-fixed")
}
