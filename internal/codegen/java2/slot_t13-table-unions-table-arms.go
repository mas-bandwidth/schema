// Slot t13-table-unions-table-arms: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("t13-table-unions-table-arms", func() error {
		return UnimplementedSlot("t13-table-unions-table-arms")
	})
}
