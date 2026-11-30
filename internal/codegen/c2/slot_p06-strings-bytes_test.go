//go:build schema_leg_c2

// The p06-strings-bytes slot test (docs/briefs/SLOT-DIGESTS.md): string(N)/bytes(N) length+align+bytes; UTF-8 and interior null. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_P06StringsBytes(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p06-strings-bytes")
}

func TestSlot_C2_P06StringsBytesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p06-strings-bytes")
}
