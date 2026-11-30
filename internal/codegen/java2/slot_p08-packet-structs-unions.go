// Slot p08-packet-structs-unions: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("p08-packet-structs-unions", func() error {
		return UnimplementedSlot("p08-packet-structs-unions")
	})
}
