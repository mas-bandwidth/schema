package fsharp

import "testing"

// TestSlot_FSharp_T17TableDefaultsRenames is slot t17-table-defaults-renames's gate: the slot is installed and its
// vectors (slotSpecs["t17-table-defaults-renames"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t17-table-defaults-renames`.
func TestSlot_FSharp_T17TableDefaultsRenames(t *testing.T) {
	slotGate(t, "t17-table-defaults-renames")
}

// TestSlot_FSharp_T17TableDefaultsRenamesNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t17-table-defaults-renames`.
func TestSlot_FSharp_T17TableDefaultsRenamesNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t17-table-defaults-renames")
}
