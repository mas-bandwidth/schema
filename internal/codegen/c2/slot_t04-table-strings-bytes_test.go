//go:build schema_leg_c2

// The t04-table-strings-bytes slot test (docs/briefs/SLOT-DIGESTS.md): string/bytes content rules over used bytes only. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T04TableStringsBytes(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t04-table-strings-bytes")
}

func TestSlot_C2_T04TableStringsBytesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t04-table-strings-bytes")
}
