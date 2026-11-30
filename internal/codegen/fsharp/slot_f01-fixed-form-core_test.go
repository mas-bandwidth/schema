package fsharp

import "testing"

// TestSlot_FSharp_F01FixedFormCore is slot f01-fixed-form-core's gate: the slot is installed and its
// vectors (slotSpecs["f01-fixed-form-core"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: f01-fixed-form-core`.
func TestSlot_FSharp_F01FixedFormCore(t *testing.T) {
	slotGate(t, "f01-fixed-form-core")
}

// TestSlot_FSharp_F01FixedFormCoreNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: f01-fixed-form-core`.
func TestSlot_FSharp_F01FixedFormCoreNegativeControl(t *testing.T) {
	slotNegativeControl(t, "f01-fixed-form-core")
}
