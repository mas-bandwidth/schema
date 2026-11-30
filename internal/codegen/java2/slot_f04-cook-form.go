// Slot f04-cook-form: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("f04-cook-form", func() error {
		return UnimplementedSlot("f04-cook-form")
	})
}
