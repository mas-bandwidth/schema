package cpp2

// t20-table-message-form — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t20-table-message-form", unimplementedSlot("t20-table-message-form"))
}
