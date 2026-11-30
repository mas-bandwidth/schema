//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T04TableStringsBytes fails at base: the t04-table-strings-bytes slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T04TableStringsBytes(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t04-table-strings-bytes")
}

// TestSlot_Rust2_T04TableStringsBytesNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T04TableStringsBytesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t04-table-strings-bytes")
}
