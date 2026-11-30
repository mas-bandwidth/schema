// Slot p04-floats-compressed: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("p04-floats-compressed", func() error {
		return UnimplementedSlot("p04-floats-compressed")
	})
}
