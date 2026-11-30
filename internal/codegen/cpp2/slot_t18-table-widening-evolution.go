package cpp2

// t18-table-widening-evolution — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t18-table-widening-evolution", unimplementedSlot("t18-table-widening-evolution"))
}
