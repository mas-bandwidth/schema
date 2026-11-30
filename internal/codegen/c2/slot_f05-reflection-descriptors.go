// Pre-wired emitter/carrier hook for the f05-reflection-descriptors slot
// (docs/briefs/SLOT-DIGESTS.md): descriptors agree with generated code; unknown constructs refuse by name. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/f05-reflection-descriptors.h.
package c2

func init() {
	registerSlot("f05-reflection-descriptors", func() error {
		return unimplementedSlot("f05-reflection-descriptors")
	})
}
