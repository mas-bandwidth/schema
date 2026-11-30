package cpp2

// p03-ranged-int — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("p03-ranged-int", unimplementedSlot("p03-ranged-int"))
}
