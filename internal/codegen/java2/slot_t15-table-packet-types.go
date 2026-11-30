// Slot t15-table-packet-types: pre-wired emitter hook. It registers with the slot registry in
// slots.go and returns unimplemented at base, so the slot's constructs refuse
// cleanly without blocking any unrelated slot's constructs.
package java2

func init() {
	registerSlot("t15-table-packet-types", func() error {
		return UnimplementedSlot("t15-table-packet-types")
	})
}
