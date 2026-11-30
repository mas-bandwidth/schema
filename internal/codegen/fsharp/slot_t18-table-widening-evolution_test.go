package fsharp

import "testing"

// TestSlot_FSharp_T18TableWideningEvolution is slot t18-table-widening-evolution's gate: the slot is installed and its
// vectors (slotSpecs["t18-table-widening-evolution"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t18-table-widening-evolution`.
func TestSlot_FSharp_T18TableWideningEvolution(t *testing.T) {
	slotGate(t, "t18-table-widening-evolution")
}

// TestSlot_FSharp_T18TableWideningEvolutionNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t18-table-widening-evolution`.
func TestSlot_FSharp_T18TableWideningEvolutionNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t18-table-widening-evolution")
}
