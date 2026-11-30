package fsharp

import "testing"

// TestSlot_FSharp_T12TableOptionals is slot t12-table-optionals's gate: the slot is installed and its
// vectors (slotSpecs["t12-table-optionals"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t12-table-optionals`.
func TestSlot_FSharp_T12TableOptionals(t *testing.T) {
	slotGate(t, "t12-table-optionals")
}

// TestSlot_FSharp_T12TableOptionalsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t12-table-optionals`.
func TestSlot_FSharp_T12TableOptionalsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t12-table-optionals")
}
