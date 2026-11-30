//go:build schema_leg_kotlin

package kotlin

import "testing"

func TestSlot_Kotlin_T19TableRetainUnknown(t *testing.T) {
	t.Fatal("t19-table-retain-unknown: missing native corpus round-trip and refusal witness")
}

func TestSlot_Kotlin_T19TableRetainUnknownNegativeControl(t *testing.T) {
	t.Fatal("t19-table-retain-unknown: missing independently observed negative control")
}
