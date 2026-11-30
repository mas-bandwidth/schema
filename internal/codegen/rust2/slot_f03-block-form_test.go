//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_F03BlockForm fails at base: the f03-block-form slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_F03BlockForm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f03-block-form")
}

// TestSlot_Rust2_F03BlockFormNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_F03BlockFormNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f03-block-form")
}
