//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_P05Int128Fixed fails at base: the p05-int128-fixed slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_P05Int128Fixed(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p05-int128-fixed")
}

// TestSlot_Rust2_P05Int128FixedNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_P05Int128FixedNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p05-int128-fixed")
}
