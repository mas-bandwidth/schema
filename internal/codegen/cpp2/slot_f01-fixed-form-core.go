package cpp2

// f01-fixed-form-core — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("f01-fixed-form-core", unimplementedSlot("f01-fixed-form-core"))
}
