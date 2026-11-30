package fsharp

import "testing"

// TestSlot_FSharp_T02TableFloats is slot t02-table-floats's gate: the slot is installed and its
// vectors (slotSpecs["t02-table-floats"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t02-table-floats`.
func TestSlot_FSharp_T02TableFloats(t *testing.T) {
	slotGate(t, "t02-table-floats")
}

// TestSlot_FSharp_T02TableFloatsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t02-table-floats`.
func TestSlot_FSharp_T02TableFloatsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t02-table-floats")
}
