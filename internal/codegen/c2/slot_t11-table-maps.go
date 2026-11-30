// Pre-wired emitter/carrier hook for the t11-table-maps slot
// (docs/briefs/SLOT-DIGESTS.md): count then key/value; repeated keys are damage. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t11-table-maps.h.
package c2

func init() {
	registerSlot("t11-table-maps", func() error {
		return unimplementedSlot("t11-table-maps")
	})
}
