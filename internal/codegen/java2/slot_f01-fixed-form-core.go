// Slot f01-fixed-form-core: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("f01-fixed-form-core", func() error {
		return UnimplementedSlot("f01-fixed-form-core")
	})
}
