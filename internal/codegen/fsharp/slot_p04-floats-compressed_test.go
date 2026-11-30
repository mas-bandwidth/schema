package fsharp

import "testing"

// TestSlot_FSharp_P04FloatsCompressed is slot p04-floats-compressed's gate: the slot is installed and its
// vectors (slotSpecs["p04-floats-compressed"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: p04-floats-compressed`.
func TestSlot_FSharp_P04FloatsCompressed(t *testing.T) {
	slotGate(t, "p04-floats-compressed")
}

// TestSlot_FSharp_P04FloatsCompressedNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: p04-floats-compressed`.
func TestSlot_FSharp_P04FloatsCompressedNegativeControl(t *testing.T) {
	slotNegativeControl(t, "p04-floats-compressed")
}
