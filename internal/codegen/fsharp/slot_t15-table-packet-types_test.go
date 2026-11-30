package fsharp

import "testing"

// TestSlot_FSharp_T15TablePacketTypes is slot t15-table-packet-types's gate: the slot is installed and its
// vectors (slotSpecs["t15-table-packet-types"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t15-table-packet-types`.
func TestSlot_FSharp_T15TablePacketTypes(t *testing.T) {
	slotGate(t, "t15-table-packet-types")
}

// TestSlot_FSharp_T15TablePacketTypesNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t15-table-packet-types`.
func TestSlot_FSharp_T15TablePacketTypesNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t15-table-packet-types")
}
