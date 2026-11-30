// Pre-wired emitter/carrier hook for the t15-table-packet-types slot
// (docs/briefs/SLOT-DIGESTS.md): embedded packet value bit-packed LSB-first; table position resumes after it. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t15-table-packet-types.h.
package c2

func init() {
	registerSlot("t15-table-packet-types", func() error {
		return unimplementedSlot("t15-table-packet-types")
	})
}
