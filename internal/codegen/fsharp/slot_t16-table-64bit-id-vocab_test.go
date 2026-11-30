package fsharp

import "testing"

// TestSlot_FSharp_T16Table64bitIdVocab is slot t16-table-64bit-id-vocab's gate: the slot is installed and its
// vectors (slotSpecs["t16-table-64bit-id-vocab"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t16-table-64bit-id-vocab`.
func TestSlot_FSharp_T16Table64bitIdVocab(t *testing.T) {
	slotGate(t, "t16-table-64bit-id-vocab")
}

// TestSlot_FSharp_T16Table64bitIdVocabNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t16-table-64bit-id-vocab`.
func TestSlot_FSharp_T16Table64bitIdVocabNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t16-table-64bit-id-vocab")
}
