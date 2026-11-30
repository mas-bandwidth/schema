package fsharp

import "testing"

// TestSlot_FSharp_T11TableMaps is slot t11-table-maps's gate: the slot is installed and its
// vectors (slotSpecs["t11-table-maps"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t11-table-maps`.
func TestSlot_FSharp_T11TableMaps(t *testing.T) {
	slotGate(t, "t11-table-maps")
}

// TestSlot_FSharp_T11TableMapsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t11-table-maps`.
func TestSlot_FSharp_T11TableMapsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t11-table-maps")
}
