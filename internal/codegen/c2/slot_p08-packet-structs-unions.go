// Pre-wired emitter/carrier hook for the p08-packet-structs-unions slot
// (docs/briefs/SLOT-DIGESTS.md): nested types, if/else, unions by tag; untaken side zeroed. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/p08-packet-structs-unions.h.
package c2

func init() {
	registerSlot("p08-packet-structs-unions", func() error {
		return unimplementedSlot("p08-packet-structs-unions")
	})
}
