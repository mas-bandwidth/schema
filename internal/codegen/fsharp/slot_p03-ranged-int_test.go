package fsharp

import "testing"

// TestSlot_FSharp_P03RangedInt is slot p03-ranged-int's gate: the slot is installed and its
// vectors (slotSpecs["p03-ranged-int"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: p03-ranged-int`.
func TestSlot_FSharp_P03RangedInt(t *testing.T) {
	slotGate(t, "p03-ranged-int")
}

// TestSlot_FSharp_P03RangedIntNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: p03-ranged-int`.
func TestSlot_FSharp_P03RangedIntNegativeControl(t *testing.T) {
	slotNegativeControl(t, "p03-ranged-int")
}
