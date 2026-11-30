//go:build schema_leg_scala

package scala

import "testing"

func TestSlot_Scala_F06CardsTable(t *testing.T) {
	t.Fatal("f06-cards-table: missing native corpus round-trip and refusal witness")
}

func TestSlot_Scala_F06CardsTableNegativeControl(t *testing.T) {
	t.Fatal("f06-cards-table: missing independently observed negative control")
}
