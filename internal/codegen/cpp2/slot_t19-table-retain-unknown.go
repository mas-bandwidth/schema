package cpp2

// t19-table-retain-unknown — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t19-table-retain-unknown", unimplementedSlot("t19-table-retain-unknown"))
}
