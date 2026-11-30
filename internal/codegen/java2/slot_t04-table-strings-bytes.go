// Slot t04-table-strings-bytes: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("t04-table-strings-bytes", func() error {
		return UnimplementedSlot("t04-table-strings-bytes")
	})
}
