package cpp2

// t21-table-json-read — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t21-table-json-read", unimplementedSlot("t21-table-json-read"))
}
