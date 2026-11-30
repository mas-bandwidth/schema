//go:build schema_leg_c2

// The t20-table-message-form slot test (docs/briefs/SLOT-DIGESTS.md): message form resave; batch shape/verdict is the oracle. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T20TableMessageForm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t20-table-message-form")
}

func TestSlot_C2_T20TableMessageFormNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t20-table-message-form")
}
