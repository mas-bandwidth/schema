package gdscript

// slotP07PacketArrays is slot p07-packet-arrays's Carrier: packet [N]T and [..N]T / [A..N]T arrays
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface packet).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_p07-packet-arrays.gd and slot_p07-packet-arrays_test.go.
func slotP07PacketArrays() (*Carrier, error) {
	return nil, errUnported("p07-packet-arrays")
}
