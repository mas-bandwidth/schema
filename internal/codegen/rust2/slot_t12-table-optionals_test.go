//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T12TableOptionals fails at base: the t12-table-optionals slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T12TableOptionals(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t12-table-optionals")
}

// TestSlot_Rust2_T12TableOptionalsNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T12TableOptionalsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t12-table-optionals")
}
