package fsharp

import "testing"

// TestSlot_FSharp_T10TableKeyedArrays is slot t10-table-keyed-arrays's gate: the slot is installed and its
// vectors (slotSpecs["t10-table-keyed-arrays"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t10-table-keyed-arrays`.
func TestSlot_FSharp_T10TableKeyedArrays(t *testing.T) {
	slotGate(t, "t10-table-keyed-arrays")
}

// TestSlot_FSharp_T10TableKeyedArraysNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t10-table-keyed-arrays`.
func TestSlot_FSharp_T10TableKeyedArraysNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t10-table-keyed-arrays")
}
