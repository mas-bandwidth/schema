package fsharp

import "testing"

// TestSlot_FSharp_F04CookForm is slot f04-cook-form's gate: the slot is installed and its
// vectors (slotSpecs["f04-cook-form"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: f04-cook-form`.
func TestSlot_FSharp_F04CookForm(t *testing.T) {
	slotGate(t, "f04-cook-form")
}

// TestSlot_FSharp_F04CookFormNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: f04-cook-form`.
func TestSlot_FSharp_F04CookFormNegativeControl(t *testing.T) {
	slotNegativeControl(t, "f04-cook-form")
}
