package fsharp

import "testing"

// TestSlot_FSharp_P02IntBits is slot p02-int-bits's gate: the slot is installed and its
// vectors (slotSpecs["p02-int-bits"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: p02-int-bits`.
func TestSlot_FSharp_P02IntBits(t *testing.T) {
	slotGate(t, "p02-int-bits")
}

// TestSlot_FSharp_P02IntBitsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: p02-int-bits`.
func TestSlot_FSharp_P02IntBitsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "p02-int-bits")
}
