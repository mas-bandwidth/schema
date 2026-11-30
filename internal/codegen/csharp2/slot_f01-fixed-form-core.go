package csharp2

import "github.com/mas-bandwidth/schema/v3/ir"

func init() {
	registerSlot("f01-fixed-form-core", func(u *ir.Unit) error {
		return unimplemented("f01-fixed-form-core")
	})
}
