package cpp2

// t17-table-defaults-renames — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t17-table-defaults-renames", unimplementedSlot("t17-table-defaults-renames"))
}
