package cpp2

// p07-packet-arrays — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("p07-packet-arrays", unimplementedSlot("p07-packet-arrays"))
}
