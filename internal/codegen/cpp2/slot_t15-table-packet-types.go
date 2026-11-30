package cpp2

// t15-table-packet-types — pre-wired emitter/carrier hook (docs/PORT-CPP2.md, THE SLOTS).
// The hook returns unimplemented at foundation; the slot's card fills it in.
func init() {
	registerSlot("t15-table-packet-types", unimplementedSlot("t15-table-packet-types"))
}
