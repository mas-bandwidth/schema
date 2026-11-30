//go:build schema_leg_c2

// The t14-table-unions-any-arm slot test (docs/briefs/SLOT-DIGESTS.md): any-arm payloads decoded by their own rules. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T14TableUnionsAnyArm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t14-table-unions-any-arm")
}

func TestSlot_C2_T14TableUnionsAnyArmNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t14-table-unions-any-arm")
}
