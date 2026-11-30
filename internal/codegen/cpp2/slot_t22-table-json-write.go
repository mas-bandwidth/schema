package cpp2

// t22-table-json-write — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t22-table-json-write", unimplementedSlot("t22-table-json-write"))
}
