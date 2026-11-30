package cpp2

// p02-int-bits — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("p02-int-bits", unimplementedSlot("p02-int-bits"))
}
