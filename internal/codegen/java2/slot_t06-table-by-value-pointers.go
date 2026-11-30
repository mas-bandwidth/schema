// Slot t06-table-by-value-pointers: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("t06-table-by-value-pointers", func() error {
		return UnimplementedSlot("t06-table-by-value-pointers")
	})
}
