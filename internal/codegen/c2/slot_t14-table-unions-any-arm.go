// Pre-wired emitter/carrier hook for the t14-table-unions-any-arm slot
// (docs/briefs/SLOT-DIGESTS.md): any-arm payloads decoded by their own rules. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t14-table-unions-any-arm.h.
package c2

func init() {
	registerSlot("t14-table-unions-any-arm", func() error {
		return unimplementedSlot("t14-table-unions-any-arm")
	})
}
