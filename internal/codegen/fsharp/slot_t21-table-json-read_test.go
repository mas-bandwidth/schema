package fsharp

import "testing"

// TestSlot_FSharp_T21TableJsonRead is slot t21-table-json-read's gate: the slot is installed and its
// vectors (slotSpecs["t21-table-json-read"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t21-table-json-read`.
func TestSlot_FSharp_T21TableJsonRead(t *testing.T) {
	slotGate(t, "t21-table-json-read")
}

// TestSlot_FSharp_T21TableJsonReadNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t21-table-json-read`.
func TestSlot_FSharp_T21TableJsonReadNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t21-table-json-read")
}
