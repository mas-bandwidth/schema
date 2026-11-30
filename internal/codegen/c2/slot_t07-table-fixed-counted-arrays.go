// Pre-wired emitter/carrier hook for the t07-table-fixed-counted-arrays slot
// (docs/briefs/SLOT-DIGESTS.md): fixed arrays carry no count; counted bounded before iteration. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t07-table-fixed-counted-arrays.h.
package c2

func init() {
	registerSlot("t07-table-fixed-counted-arrays", func() error {
		return unimplementedSlot("t07-table-fixed-counted-arrays")
	})
}
