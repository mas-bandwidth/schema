package cpp2

// t12-table-optionals — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t12-table-optionals", unimplementedSlot("t12-table-optionals"))
}
