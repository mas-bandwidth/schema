package fsharp

import "testing"

// TestSlot_FSharp_T08TableUnboundedLists is slot t08-table-unbounded-lists's gate: the slot is installed and its
// vectors (slotSpecs["t08-table-unbounded-lists"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t08-table-unbounded-lists`.
func TestSlot_FSharp_T08TableUnboundedLists(t *testing.T) {
	slotGate(t, "t08-table-unbounded-lists")
}

// TestSlot_FSharp_T08TableUnboundedListsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t08-table-unbounded-lists`.
func TestSlot_FSharp_T08TableUnboundedListsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t08-table-unbounded-lists")
}
