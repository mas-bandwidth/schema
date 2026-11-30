// Slot p05-int128-fixed: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("p05-int128-fixed", func() error {
		return UnimplementedSlot("p05-int128-fixed")
	})
}
