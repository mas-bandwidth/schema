// Slot t07-table-fixed-counted-arrays: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("t07-table-fixed-counted-arrays", func() error {
		return UnimplementedSlot("t07-table-fixed-counted-arrays")
	})
}
