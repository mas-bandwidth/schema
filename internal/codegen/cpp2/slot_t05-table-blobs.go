package cpp2

// t05-table-blobs — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t05-table-blobs", unimplementedSlot("t05-table-blobs"))
}
