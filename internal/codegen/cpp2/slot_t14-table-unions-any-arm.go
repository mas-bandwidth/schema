package cpp2

// t14-table-unions-any-arm — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t14-table-unions-any-arm", unimplementedSlot("t14-table-unions-any-arm"))
}
