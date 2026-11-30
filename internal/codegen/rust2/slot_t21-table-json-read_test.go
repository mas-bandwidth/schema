//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T21TableJsonRead fails at base: the t21-table-json-read slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T21TableJsonRead(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t21-table-json-read")
}

// TestSlot_Rust2_T21TableJsonReadNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T21TableJsonReadNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t21-table-json-read")
}
