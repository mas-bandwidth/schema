package fsharp

import "testing"

// TestSlot_FSharp_T04TableStringsBytes is slot t04-table-strings-bytes's gate: the slot is installed and its
// vectors (slotSpecs["t04-table-strings-bytes"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t04-table-strings-bytes`.
func TestSlot_FSharp_T04TableStringsBytes(t *testing.T) {
	slotGate(t, "t04-table-strings-bytes")
}

// TestSlot_FSharp_T04TableStringsBytesNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t04-table-strings-bytes`.
func TestSlot_FSharp_T04TableStringsBytesNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t04-table-strings-bytes")
}
