// Pre-wired emitter/carrier hook for the p03-ranged-int slot
// (docs/briefs/SLOT-DIGESTS.md): PUT_RANGED/GET_RANGED, unsigned offset, never clamp. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/p03-ranged-int.h.
package c2

func init() {
	registerSlot("p03-ranged-int", func() error {
		return unimplementedSlot("p03-ranged-int")
	})
}
