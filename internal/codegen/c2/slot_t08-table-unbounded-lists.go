// Pre-wired emitter/carrier hook for the t08-table-unbounded-lists slot
// (docs/briefs/SLOT-DIGESTS.md): count-then-elements; hostile counts refuse without allocating. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t08-table-unbounded-lists.h.
package c2

func init() {
	registerSlot("t08-table-unbounded-lists", func() error {
		return unimplementedSlot("t08-table-unbounded-lists")
	})
}
