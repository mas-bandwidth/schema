package cpp2

// t07-table-fixed-counted-arrays — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t07-table-fixed-counted-arrays", unimplementedSlot("t07-table-fixed-counted-arrays"))
}
