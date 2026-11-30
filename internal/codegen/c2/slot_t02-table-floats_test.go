//go:build schema_leg_c2

// The t02-table-floats slot test (docs/briefs/SLOT-DIGESTS.md): table float encoding with the non-finite rule. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T02TableFloats(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t02-table-floats")
}

func TestSlot_C2_T02TableFloatsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t02-table-floats")
}
