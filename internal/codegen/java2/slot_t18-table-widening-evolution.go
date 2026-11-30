// Slot t18-table-widening-evolution: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("t18-table-widening-evolution", func() error {
		return UnimplementedSlot("t18-table-widening-evolution")
	})
}
