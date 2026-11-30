//go:build schema_leg_c2

// The f06-cards-table slot test (docs/briefs/SLOT-DIGESTS.md): the table form Card.schema uses; composition order is the oracle. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_F06CardsTable(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f06-cards-table")
}

func TestSlot_C2_F06CardsTableNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f06-cards-table")
}
