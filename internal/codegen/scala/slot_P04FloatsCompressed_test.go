//go:build schema_leg_scala

package scala

import "testing"

func TestSlot_Scala_P04FloatsCompressed(t *testing.T) {
	t.Fatal("p04-floats-compressed: missing native corpus round-trip and refusal witness")
}

func TestSlot_Scala_P04FloatsCompressedNegativeControl(t *testing.T) {
	t.Fatal("p04-floats-compressed: missing independently observed negative control")
}
