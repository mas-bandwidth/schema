//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T22TableJsonWrite fails at base: the t22-table-json-write slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T22TableJsonWrite(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t22-table-json-write")
}

// TestSlot_Rust2_T22TableJsonWriteNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T22TableJsonWriteNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t22-table-json-write")
}
