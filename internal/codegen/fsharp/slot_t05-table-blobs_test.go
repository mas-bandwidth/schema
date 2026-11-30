package fsharp

import "testing"

// TestSlot_FSharp_T05TableBlobs is slot t05-table-blobs's gate: the slot is installed and its
// vectors (slotSpecs["t05-table-blobs"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t05-table-blobs`.
func TestSlot_FSharp_T05TableBlobs(t *testing.T) {
	slotGate(t, "t05-table-blobs")
}

// TestSlot_FSharp_T05TableBlobsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t05-table-blobs`.
func TestSlot_FSharp_T05TableBlobsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t05-table-blobs")
}
