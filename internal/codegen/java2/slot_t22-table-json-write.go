// Slot t22-table-json-write: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("t22-table-json-write", func() error {
		return UnimplementedSlot("t22-table-json-write")
	})
}
