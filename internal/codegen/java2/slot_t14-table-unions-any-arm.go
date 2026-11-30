// Slot t14-table-unions-any-arm: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("t14-table-unions-any-arm", func() error {
		return UnimplementedSlot("t14-table-unions-any-arm")
	})
}
