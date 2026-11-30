// Pre-wired emitter/carrier hook for the t01-table-scalars slot
// (docs/briefs/SLOT-DIGESTS.md): per-field references on the table wire; the 4 verdict. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t01-table-scalars.h.
package c2

func init() {
	registerSlot("t01-table-scalars", func() error {
		return unimplementedSlot("t01-table-scalars")
	})
}
