// Pre-wired emitter/carrier hook for the t06-table-by-value-pointers slot
// (docs/briefs/SLOT-DIGESTS.md): references name id-table slots, never invented offsets. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t06-table-by-value-pointers.h.
package c2

func init() {
	registerSlot("t06-table-by-value-pointers", func() error {
		return unimplementedSlot("t06-table-by-value-pointers")
	})
}
