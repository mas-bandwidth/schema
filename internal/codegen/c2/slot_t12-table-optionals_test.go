//go:build schema_leg_c2

// The t12-table-optionals slot test (docs/briefs/SLOT-DIGESTS.md): presence marker; absent = zero form unless a default is declared. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T12TableOptionals(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t12-table-optionals")
}

func TestSlot_C2_T12TableOptionalsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t12-table-optionals")
}
