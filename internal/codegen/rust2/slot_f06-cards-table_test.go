//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_F06CardsTable fails at base: the f06-cards-table slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_F06CardsTable(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f06-cards-table")
}

// TestSlot_Rust2_F06CardsTableNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_F06CardsTableNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f06-cards-table")
}
