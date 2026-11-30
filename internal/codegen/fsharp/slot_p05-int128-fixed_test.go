package fsharp

import "testing"

// TestSlot_FSharp_P05Int128Fixed is slot p05-int128-fixed's gate: the slot is installed and its
// vectors (slotSpecs["p05-int128-fixed"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: p05-int128-fixed`.
func TestSlot_FSharp_P05Int128Fixed(t *testing.T) {
	slotGate(t, "p05-int128-fixed")
}

// TestSlot_FSharp_P05Int128FixedNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: p05-int128-fixed`.
func TestSlot_FSharp_P05Int128FixedNegativeControl(t *testing.T) {
	slotNegativeControl(t, "p05-int128-fixed")
}
