package fsharp

import "testing"

// TestSlot_FSharp_P07PacketArrays is slot p07-packet-arrays's gate: the slot is installed and its
// vectors (slotSpecs["p07-packet-arrays"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: p07-packet-arrays`.
func TestSlot_FSharp_P07PacketArrays(t *testing.T) {
	slotGate(t, "p07-packet-arrays")
}

// TestSlot_FSharp_P07PacketArraysNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: p07-packet-arrays`.
func TestSlot_FSharp_P07PacketArraysNegativeControl(t *testing.T) {
	slotNegativeControl(t, "p07-packet-arrays")
}
