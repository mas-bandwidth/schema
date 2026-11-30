package fsharp

import "testing"

// TestSlot_FSharp_F03BlockForm is slot f03-block-form's gate: the slot is installed and its
// vectors (slotSpecs["f03-block-form"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: f03-block-form`.
func TestSlot_FSharp_F03BlockForm(t *testing.T) {
	slotGate(t, "f03-block-form")
}

// TestSlot_FSharp_F03BlockFormNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: f03-block-form`.
func TestSlot_FSharp_F03BlockFormNegativeControl(t *testing.T) {
	slotNegativeControl(t, "f03-block-form")
}
