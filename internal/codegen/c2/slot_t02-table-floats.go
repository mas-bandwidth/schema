// Pre-wired emitter/carrier hook for the t02-table-floats slot
// (docs/briefs/SLOT-DIGESTS.md): table float encoding with the non-finite rule. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t02-table-floats.h.
package c2

func init() {
	registerSlot("t02-table-floats", func() error {
		return unimplementedSlot("t02-table-floats")
	})
}
