// Pre-wired emitter/carrier hook for the f04-cook-form slot
// (docs/briefs/SLOT-DIGESTS.md): cook framing (little-endian SCHMCOOK) and canonical node dump. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/f04-cook-form.h.
package c2

func init() {
	registerSlot("f04-cook-form", func() error {
		return unimplementedSlot("f04-cook-form")
	})
}
