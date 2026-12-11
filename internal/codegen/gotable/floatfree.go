package gotable

import (
	"sync"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// Keep the full runtime package and its digest stable. Float-free units
// alias only the dependency-closed subset that is identical across both
// families. In particular, their narrower message shape stays local.
var loadSharedRuntime = sync.OnceValues(func() (*sharedRuntime, error) { return buildSharedRuntime(nil) })
var loadIntegerShim = sync.OnceValues(func() (*sharedRuntime, error) {
	full, err := loadSharedRuntime()
	if err != nil {
		return nil, err
	}
	return buildSharedRuntime(full)
})

func sharedForUnit(u *ir.Unit) (*sharedRuntime, error) {
	if unitHasFloat(u) {
		return loadSharedRuntime()
	}
	return loadIntegerShim()
}

// unitHasFloat includes imported declarations, constants and payload arms.
func unitHasFloat(u *ir.Unit) bool {
	for _, c := range u.Consts {
		if c.IsFloat {
			return true
		}
	}
	fields := func(fs []*ir.Field) bool {
		for _, f := range fs {
			if f.Type.Kind == ir.TFloat32 || f.Type.Kind == ir.TFloat64 {
				return true
			}
		}
		return false
	}
	for _, st := range u.Tables {
		if fields(st.Fields) {
			return true
		}
	}
	for _, st := range u.Structs {
		if fields(st.Fields) {
			return true
		}
	}
	for _, un := range u.Unions {
		for _, arm := range un.Variants {
			if arm.F != nil && fields([]*ir.Field{arm.F}) {
				return true
			}
		}
	}
	for _, un := range u.TableUnions {
		for _, arm := range un.Variants {
			if arm.F != nil && fields([]*ir.Field{arm.F}) {
				return true
			}
		}
	}
	return false
}

// Float sections are selected at their emission sites, before formatting.
func floatSource(anyFloat bool, source string) string {
	if anyFloat {
		return source
	}
	return ""
}

func chooseFloatSource(anyFloat bool, withFloat, withoutFloat string) string {
	if anyFloat {
		return withFloat
	}
	return withoutFloat
}
