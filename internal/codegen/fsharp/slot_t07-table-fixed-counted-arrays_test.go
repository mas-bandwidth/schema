package fsharp

import "testing"

// TestSlot_FSharp_T07TableFixedCountedArrays is slot t07-table-fixed-counted-arrays's gate: the slot is installed and its
// vectors (slotSpecs["t07-table-fixed-counted-arrays"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t07-table-fixed-counted-arrays`.
func TestSlot_FSharp_T07TableFixedCountedArrays(t *testing.T) {
	slotGate(t, "t07-table-fixed-counted-arrays")
}

// TestSlot_FSharp_T07TableFixedCountedArraysNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t07-table-fixed-counted-arrays`.
func TestSlot_FSharp_T07TableFixedCountedArraysNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t07-table-fixed-counted-arrays")
}
