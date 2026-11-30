package fsharp

import "testing"

// TestSlot_FSharp_F02FixedFormEvolution is slot f02-fixed-form-evolution's gate: the slot is installed and its
// vectors (slotSpecs["f02-fixed-form-evolution"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: f02-fixed-form-evolution`.
func TestSlot_FSharp_F02FixedFormEvolution(t *testing.T) {
	slotGate(t, "f02-fixed-form-evolution")
}

// TestSlot_FSharp_F02FixedFormEvolutionNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: f02-fixed-form-evolution`.
func TestSlot_FSharp_F02FixedFormEvolutionNegativeControl(t *testing.T) {
	slotNegativeControl(t, "f02-fixed-form-evolution")
}
