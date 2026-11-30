// Pre-wired emitter/carrier hook for the t13-table-unions-table-arms slot
// (docs/briefs/SLOT-DIGESTS.md): tag then the selected table arm; tag above count refuses. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t13-table-unions-table-arms.h.
package c2

func init() {
	registerSlot("t13-table-unions-table-arms", func() error {
		return unimplementedSlot("t13-table-unions-table-arms")
	})
}
