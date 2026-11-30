package cpp2

// f05-reflection-descriptors — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("f05-reflection-descriptors", unimplementedSlot("f05-reflection-descriptors"))
}
