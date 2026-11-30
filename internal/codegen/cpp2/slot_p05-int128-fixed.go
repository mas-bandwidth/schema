package cpp2

// p05-int128-fixed — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("p05-int128-fixed", unimplementedSlot("p05-int128-fixed"))
}
