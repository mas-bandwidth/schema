//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T17TableDefaultsRenames fails at base: the t17-table-defaults-renames slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T17TableDefaultsRenames(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t17-table-defaults-renames")
}

// TestSlot_Rust2_T17TableDefaultsRenamesNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T17TableDefaultsRenamesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t17-table-defaults-renames")
}
