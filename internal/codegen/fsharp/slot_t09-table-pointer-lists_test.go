package fsharp

import "testing"

// TestSlot_FSharp_T09TablePointerLists is slot t09-table-pointer-lists's gate: the slot is installed and its
// vectors (slotSpecs["t09-table-pointer-lists"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t09-table-pointer-lists`.
func TestSlot_FSharp_T09TablePointerLists(t *testing.T) {
	slotGate(t, "t09-table-pointer-lists")
}

// TestSlot_FSharp_T09TablePointerListsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t09-table-pointer-lists`.
func TestSlot_FSharp_T09TablePointerListsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t09-table-pointer-lists")
}
