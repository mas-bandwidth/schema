package fsharp

import "testing"

// TestSlot_FSharp_T01TableScalars is slot t01-table-scalars's gate: the slot is installed and its
// vectors (slotSpecs["t01-table-scalars"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t01-table-scalars`.
func TestSlot_FSharp_T01TableScalars(t *testing.T) {
	slotGate(t, "t01-table-scalars")
}

// TestSlot_FSharp_T01TableScalarsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t01-table-scalars`.
func TestSlot_FSharp_T01TableScalarsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t01-table-scalars")
}
