// Pre-wired emitter/carrier hook for the p05-int128-fixed slot
// (docs/briefs/SLOT-DIGESTS.md): uint128, ranged int128, fixed(I,F)/ufixed(I,F). At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/p05-int128-fixed.h.
package c2

func init() {
	registerSlot("p05-int128-fixed", func() error {
		return unimplementedSlot("p05-int128-fixed")
	})
}
