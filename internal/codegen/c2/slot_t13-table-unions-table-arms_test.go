//go:build schema_leg_c2

// The t13-table-unions-table-arms slot test (docs/briefs/SLOT-DIGESTS.md): tag then the selected table arm; tag above count refuses. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T13TableUnionsTableArms(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t13-table-unions-table-arms")
}

func TestSlot_C2_T13TableUnionsTableArmsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t13-table-unions-table-arms")
}
