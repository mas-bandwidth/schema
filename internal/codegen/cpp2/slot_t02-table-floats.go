package cpp2

// t02-table-floats — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t02-table-floats", unimplementedSlot("t02-table-floats"))
}
