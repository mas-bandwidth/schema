package cpp2

// f03-block-form — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("f03-block-form", unimplementedSlot("f03-block-form"))
}
