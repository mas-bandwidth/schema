package fsharp

import "testing"

// TestSlot_FSharp_P01ConstEnumFlags is slot p01-const-enum-flags's gate: the slot is installed and its
// vectors (slotSpecs["p01-const-enum-flags"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: p01-const-enum-flags`.
func TestSlot_FSharp_P01ConstEnumFlags(t *testing.T) {
	slotGate(t, "p01-const-enum-flags")
}

// TestSlot_FSharp_P01ConstEnumFlagsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: p01-const-enum-flags`.
func TestSlot_FSharp_P01ConstEnumFlagsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "p01-const-enum-flags")
}
