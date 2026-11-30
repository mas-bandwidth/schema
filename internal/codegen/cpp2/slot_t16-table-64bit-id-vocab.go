package cpp2

// t16-table-64bit-id-vocab — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t16-table-64bit-id-vocab", unimplementedSlot("t16-table-64bit-id-vocab"))
}
