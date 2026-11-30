package cpp2

// t01-table-scalars — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t01-table-scalars", unimplementedSlot("t01-table-scalars"))
}
