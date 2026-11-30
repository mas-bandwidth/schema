// Slot f06-cards-table: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("f06-cards-table", func() error {
		return UnimplementedSlot("f06-cards-table")
	})
}
