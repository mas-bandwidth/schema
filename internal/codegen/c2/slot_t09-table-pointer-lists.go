// Pre-wired emitter/carrier hook for the t09-table-pointer-lists slot
// (docs/briefs/SLOT-DIGESTS.md): list count rule first, then each reference. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t09-table-pointer-lists.h.
package c2

func init() {
	registerSlot("t09-table-pointer-lists", func() error {
		return unimplementedSlot("t09-table-pointer-lists")
	})
}
