package cpp2

// t08-table-unbounded-lists — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t08-table-unbounded-lists", unimplementedSlot("t08-table-unbounded-lists"))
}
