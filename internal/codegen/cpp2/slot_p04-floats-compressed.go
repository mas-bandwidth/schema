package cpp2

// p04-floats-compressed — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("p04-floats-compressed", unimplementedSlot("p04-floats-compressed"))
}
