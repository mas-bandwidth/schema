package cpp2

// t10-table-keyed-arrays — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t10-table-keyed-arrays", unimplementedSlot("t10-table-keyed-arrays"))
}
