//go:build schema_leg_c2

// The t22-table-json-write slot test (docs/briefs/SLOT-DIGESTS.md): canonical 16 text, byte-exact against pinned json/ files. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T22TableJsonWrite(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t22-table-json-write")
}

func TestSlot_C2_T22TableJsonWriteNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t22-table-json-write")
}
