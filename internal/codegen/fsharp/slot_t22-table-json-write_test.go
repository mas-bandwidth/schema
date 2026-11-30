package fsharp

import "testing"

// TestSlot_FSharp_T22TableJsonWrite is slot t22-table-json-write's gate: the slot is installed and its
// vectors (slotSpecs["t22-table-json-write"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t22-table-json-write`.
func TestSlot_FSharp_T22TableJsonWrite(t *testing.T) {
	slotGate(t, "t22-table-json-write")
}

// TestSlot_FSharp_T22TableJsonWriteNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t22-table-json-write`.
func TestSlot_FSharp_T22TableJsonWriteNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t22-table-json-write")
}
