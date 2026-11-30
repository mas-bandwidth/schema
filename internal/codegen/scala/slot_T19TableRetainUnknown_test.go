//go:build schema_leg_scala

package scala

import "testing"

func TestSlot_Scala_T19TableRetainUnknown(t *testing.T) {
	t.Fatal("t19-table-retain-unknown: missing native corpus round-trip and refusal witness")
}

func TestSlot_Scala_T19TableRetainUnknownNegativeControl(t *testing.T) {
	t.Fatal("t19-table-retain-unknown: missing independently observed negative control")
}
