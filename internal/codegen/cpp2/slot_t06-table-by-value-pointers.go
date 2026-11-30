package cpp2

// t06-table-by-value-pointers — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t06-table-by-value-pointers", unimplementedSlot("t06-table-by-value-pointers"))
}
