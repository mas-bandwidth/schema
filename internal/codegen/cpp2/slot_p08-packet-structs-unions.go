package cpp2

// p08-packet-structs-unions — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("p08-packet-structs-unions", unimplementedSlot("p08-packet-structs-unions"))
}
