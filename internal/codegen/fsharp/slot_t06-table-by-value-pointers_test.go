package fsharp

import "testing"

// TestSlot_FSharp_T06TableByValuePointers is slot t06-table-by-value-pointers's gate: the slot is installed and its
// vectors (slotSpecs["t06-table-by-value-pointers"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t06-table-by-value-pointers`.
func TestSlot_FSharp_T06TableByValuePointers(t *testing.T) {
	slotGate(t, "t06-table-by-value-pointers")
}

// TestSlot_FSharp_T06TableByValuePointersNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t06-table-by-value-pointers`.
func TestSlot_FSharp_T06TableByValuePointersNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t06-table-by-value-pointers")
}
