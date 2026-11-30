//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_P06StringsBytes fails at base: the p06-strings-bytes slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_P06StringsBytes(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p06-strings-bytes")
}

// TestSlot_Rust2_P06StringsBytesNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_P06StringsBytesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p06-strings-bytes")
}
