package csharp2

import "github.com/mas-bandwidth/schema/v3/ir"

func init() {
	registerSlot("p03-ranged-int", func(u *ir.Unit) error {
		return unimplemented("p03-ranged-int")
	})
}
