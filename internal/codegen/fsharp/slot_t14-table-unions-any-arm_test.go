package fsharp

import "testing"

// TestSlot_FSharp_T14TableUnionsAnyArm is slot t14-table-unions-any-arm's gate: the slot is installed and its
// vectors (slotSpecs["t14-table-unions-any-arm"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t14-table-unions-any-arm`.
func TestSlot_FSharp_T14TableUnionsAnyArm(t *testing.T) {
	slotGate(t, "t14-table-unions-any-arm")
}

// TestSlot_FSharp_T14TableUnionsAnyArmNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t14-table-unions-any-arm`.
func TestSlot_FSharp_T14TableUnionsAnyArmNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t14-table-unions-any-arm")
}
