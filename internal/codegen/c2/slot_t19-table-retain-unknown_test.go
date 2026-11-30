//go:build schema_leg_c2

// The t19-table-retain-unknown slot test (docs/briefs/SLOT-DIGESTS.md): unknown content retained byte-exact where the case says retain. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T19TableRetainUnknown(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t19-table-retain-unknown")
}

func TestSlot_C2_T19TableRetainUnknownNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t19-table-retain-unknown")
}
