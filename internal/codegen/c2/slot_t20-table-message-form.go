// Pre-wired emitter/carrier hook for the t20-table-message-form slot
// (docs/briefs/SLOT-DIGESTS.md): message form resave; batch shape/verdict is the oracle. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t20-table-message-form.h.
package c2

func init() {
	registerSlot("t20-table-message-form", func() error {
		return unimplementedSlot("t20-table-message-form")
	})
}
