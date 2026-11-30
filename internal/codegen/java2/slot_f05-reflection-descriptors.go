// Slot f05-reflection-descriptors: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("f05-reflection-descriptors", func() error {
		return UnimplementedSlot("f05-reflection-descriptors")
	})
}
