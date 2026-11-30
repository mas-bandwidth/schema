//go:build schema_leg_scala

package scala

import "testing"

func TestSlot_Scala_P02IntBits(t *testing.T) {
	t.Fatal("p02-int-bits: missing native corpus round-trip and refusal witness")
}

func TestSlot_Scala_P02IntBitsNegativeControl(t *testing.T) {
	t.Fatal("p02-int-bits: missing independently observed negative control")
}
