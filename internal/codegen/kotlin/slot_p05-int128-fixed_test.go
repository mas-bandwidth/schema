//go:build schema_leg_kotlin

package kotlin

import "testing"

func TestSlot_Kotlin_P05Int128Fixed(t *testing.T) {
	t.Fatal("p05-int128-fixed: missing native corpus round-trip and refusal witness")
}

func TestSlot_Kotlin_P05Int128FixedNegativeControl(t *testing.T) {
	t.Fatal("p05-int128-fixed: missing independently observed negative control")
}
