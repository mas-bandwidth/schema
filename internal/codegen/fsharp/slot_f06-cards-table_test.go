package fsharp

import "testing"

// TestSlot_FSharp_F06CardsTable is slot f06-cards-table's gate: the slot is installed and its
// vectors (slotSpecs["f06-cards-table"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: f06-cards-table`.
func TestSlot_FSharp_F06CardsTable(t *testing.T) {
	slotGate(t, "f06-cards-table")
}

// TestSlot_FSharp_F06CardsTableNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: f06-cards-table`.
func TestSlot_FSharp_F06CardsTableNegativeControl(t *testing.T) {
	slotNegativeControl(t, "f06-cards-table")
}
