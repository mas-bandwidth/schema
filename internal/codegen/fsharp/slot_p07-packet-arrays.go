package fsharp

// Slot p07-packet-arrays (packet): fixed arrays [N]T and counted arrays [Min..N]T.
//
// The card that carries this slot replaces installP07PacketArrays's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_p07-packet-arrays.fs, its gate slot_p07-packet-arrays-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installP07PacketArrays(r *Registry) error {
	_ = r
	return errUnported("p07-packet-arrays")
}
