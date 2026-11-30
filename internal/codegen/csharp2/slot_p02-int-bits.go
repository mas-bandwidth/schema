package csharp2

import "github.com/mas-bandwidth/schema/v3/ir"

func init() {
	registerSlot("p02-int-bits", func(u *ir.Unit) error {
		return unimplemented("p02-int-bits")
	})
}
