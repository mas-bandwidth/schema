// Pre-wired emitter/carrier hook for the t21-table-json-read slot
// (docs/briefs/SLOT-DIGESTS.md): member names match fields; 16 number/text rules; hostile verdicts are law. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t21-table-json-read.h.
package c2

func init() {
	registerSlot("t21-table-json-read", func() error {
		return unimplementedSlot("t21-table-json-read")
	})
}
