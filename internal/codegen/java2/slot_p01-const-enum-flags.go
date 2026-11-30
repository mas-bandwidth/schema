// Slot p01-const-enum-flags: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("p01-const-enum-flags", func() error {
		return UnimplementedSlot("p01-const-enum-flags")
	})
}
