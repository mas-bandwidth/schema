package cpp2

// t09-table-pointer-lists — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t09-table-pointer-lists", unimplementedSlot("t09-table-pointer-lists"))
}
