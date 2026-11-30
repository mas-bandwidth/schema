//go:build schema_leg_c2

// The f04-cook-form slot test (docs/briefs/SLOT-DIGESTS.md): cook framing (little-endian SCHMCOOK) and canonical node dump. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_F04CookForm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f04-cook-form")
}

func TestSlot_C2_F04CookFormNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f04-cook-form")
}
