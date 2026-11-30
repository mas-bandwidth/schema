// Pre-wired emitter/carrier hook for the t18-table-widening-evolution slot
// (docs/briefs/SLOT-DIGESTS.md): widening accepts older layouts and reports the class honestly. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t18-table-widening-evolution.h.
package c2

func init() {
	registerSlot("t18-table-widening-evolution", func() error {
		return unimplementedSlot("t18-table-widening-evolution")
	})
}
