package cpp2

// t13-table-unions-table-arms — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t13-table-unions-table-arms", unimplementedSlot("t13-table-unions-table-arms"))
}
