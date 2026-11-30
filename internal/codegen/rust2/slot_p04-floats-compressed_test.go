//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_P04FloatsCompressed fails at base: the p04-floats-compressed slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_P04FloatsCompressed(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p04-floats-compressed")
}

// TestSlot_Rust2_P04FloatsCompressedNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_P04FloatsCompressedNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p04-floats-compressed")
}
