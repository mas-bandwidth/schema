// Pre-wired emitter/carrier hook for the t19-table-retain-unknown slot
// (docs/briefs/SLOT-DIGESTS.md): unknown content retained byte-exact where the case says retain. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t19-table-retain-unknown.h.
package c2

func init() {
	registerSlot("t19-table-retain-unknown", func() error {
		return unimplementedSlot("t19-table-retain-unknown")
	})
}
