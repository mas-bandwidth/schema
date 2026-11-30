// Slot p02-int-bits: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("p02-int-bits", func() error {
		return UnimplementedSlot("p02-int-bits")
	})
}
