// Slot t16-table-64bit-id-vocab: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("t16-table-64bit-id-vocab", func() error {
		return UnimplementedSlot("t16-table-64bit-id-vocab")
	})
}
