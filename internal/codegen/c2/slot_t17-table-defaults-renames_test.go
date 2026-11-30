//go:build schema_leg_c2

// The t17-table-defaults-renames slot test (docs/briefs/SLOT-DIGESTS.md): defaults initialize, never elide; renames read under current name. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T17TableDefaultsRenames(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t17-table-defaults-renames")
}

func TestSlot_C2_T17TableDefaultsRenamesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t17-table-defaults-renames")
}
