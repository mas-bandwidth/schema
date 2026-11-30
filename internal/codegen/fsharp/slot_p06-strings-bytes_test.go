package fsharp

import "testing"

// TestSlot_FSharp_P06StringsBytes is slot p06-strings-bytes's gate: the slot is installed and its
// vectors (slotSpecs["p06-strings-bytes"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: p06-strings-bytes`.
func TestSlot_FSharp_P06StringsBytes(t *testing.T) {
	slotGate(t, "p06-strings-bytes")
}

// TestSlot_FSharp_P06StringsBytesNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: p06-strings-bytes`.
func TestSlot_FSharp_P06StringsBytesNegativeControl(t *testing.T) {
	slotNegativeControl(t, "p06-strings-bytes")
}
