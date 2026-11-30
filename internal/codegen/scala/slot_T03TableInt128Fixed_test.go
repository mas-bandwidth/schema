//go:build schema_leg_scala

package scala

import "testing"

func TestSlot_Scala_T03TableInt128Fixed(t *testing.T) {
	t.Fatal("t03-table-int128-fixed: missing native corpus round-trip and refusal witness")
}

func TestSlot_Scala_T03TableInt128FixedNegativeControl(t *testing.T) {
	t.Fatal("t03-table-int128-fixed: missing independently observed negative control")
}
