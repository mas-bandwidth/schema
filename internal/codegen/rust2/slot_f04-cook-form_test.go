//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_F04CookForm fails at base: the f04-cook-form slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_F04CookForm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f04-cook-form")
}

// TestSlot_Rust2_F04CookFormNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_F04CookFormNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f04-cook-form")
}
