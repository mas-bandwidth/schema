package cpp2

// f04-cook-form — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("f04-cook-form", unimplementedSlot("f04-cook-form"))
}
