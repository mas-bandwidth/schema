//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T20TableMessageForm fails at base: the t20-table-message-form slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T20TableMessageForm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t20-table-message-form")
}

// TestSlot_Rust2_T20TableMessageFormNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T20TableMessageFormNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t20-table-message-form")
}
