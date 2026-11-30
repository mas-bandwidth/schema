package fsharp

import "testing"

// TestSlot_FSharp_P08PacketStructsUnions is slot p08-packet-structs-unions's gate: the slot is installed and its
// vectors (slotSpecs["p08-packet-structs-unions"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: p08-packet-structs-unions`.
func TestSlot_FSharp_P08PacketStructsUnions(t *testing.T) {
	slotGate(t, "p08-packet-structs-unions")
}

// TestSlot_FSharp_P08PacketStructsUnionsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: p08-packet-structs-unions`.
func TestSlot_FSharp_P08PacketStructsUnionsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "p08-packet-structs-unions")
}
