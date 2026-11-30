//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T03TableInt128Fixed fails at base: the t03-table-int128-fixed slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T03TableInt128Fixed(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t03-table-int128-fixed")
}

// TestSlot_Rust2_T03TableInt128FixedNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T03TableInt128FixedNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t03-table-int128-fixed")
}
