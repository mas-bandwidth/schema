package cpp2

// f02-fixed-form-evolution — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("f02-fixed-form-evolution", unimplementedSlot("f02-fixed-form-evolution"))
}
