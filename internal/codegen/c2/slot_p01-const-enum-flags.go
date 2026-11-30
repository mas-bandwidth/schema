// Pre-wired emitter/carrier hook for the p01-const-enum-flags slot
// (docs/briefs/SLOT-DIGESTS.md): const, reserved, enum ordinal, flags raw bits. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/p01-const-enum-flags.h.
package c2

func init() {
	registerSlot("p01-const-enum-flags", func() error {
		return unimplementedSlot("p01-const-enum-flags")
	})
}
