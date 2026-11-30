// Pre-wired emitter/carrier hook for the t10-table-keyed-arrays slot
// (docs/briefs/SLOT-DIGESTS.md): key+element pairs in declared order. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t10-table-keyed-arrays.h.
package c2

func init() {
	registerSlot("t10-table-keyed-arrays", func() error {
		return unimplementedSlot("t10-table-keyed-arrays")
	})
}
