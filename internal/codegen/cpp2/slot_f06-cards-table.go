package cpp2

// f06-cards-table — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("f06-cards-table", unimplementedSlot("f06-cards-table"))
}
