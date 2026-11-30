package fsharp

import "testing"

// TestSlot_FSharp_T13TableUnionsTableArms is slot t13-table-unions-table-arms's gate: the slot is installed and its
// vectors (slotSpecs["t13-table-unions-table-arms"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t13-table-unions-table-arms`.
func TestSlot_FSharp_T13TableUnionsTableArms(t *testing.T) {
	slotGate(t, "t13-table-unions-table-arms")
}

// TestSlot_FSharp_T13TableUnionsTableArmsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t13-table-unions-table-arms`.
func TestSlot_FSharp_T13TableUnionsTableArmsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t13-table-unions-table-arms")
}
