package cpp2

// t03-table-int128-fixed — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t03-table-int128-fixed", unimplementedSlot("t03-table-int128-fixed"))
}
