package fsharp

import "testing"

// TestSlot_FSharp_T19TableRetainUnknown is slot t19-table-retain-unknown's gate: the slot is installed and its
// vectors (slotSpecs["t19-table-retain-unknown"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t19-table-retain-unknown`.
func TestSlot_FSharp_T19TableRetainUnknown(t *testing.T) {
	slotGate(t, "t19-table-retain-unknown")
}

// TestSlot_FSharp_T19TableRetainUnknownNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t19-table-retain-unknown`.
func TestSlot_FSharp_T19TableRetainUnknownNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t19-table-retain-unknown")
}
