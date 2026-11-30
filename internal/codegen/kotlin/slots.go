package kotlin

import (
	"fmt"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	f01 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/f01-fixed-form-core"
	f02 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/f02-fixed-form-evolution"
	f03 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/f03-block-form"
	f04 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/f04-cook-form"
	f05 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/f05-reflection-descriptors"
	f06 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/f06-cards-table"
	p01 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/p01-const-enum-flags"
	p02 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/p02-int-bits"
	p03 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/p03-ranged-int"
	p04 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/p04-floats-compressed"
	p05 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/p05-int128-fixed"
	p06 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/p06-strings-bytes"
	p07 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/p07-packet-arrays"
	p08 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/p08-packet-structs-unions"
	t01 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t01-table-scalars"
	t02 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t02-table-floats"
	t03 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t03-table-int128-fixed"
	t04 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t04-table-strings-bytes"
	t05 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t05-table-blobs"
	t06 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t06-table-by-value-pointers"
	t07 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t07-table-fixed-counted-arrays"
	t08 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t08-table-unbounded-lists"
	t09 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t09-table-pointer-lists"
	t10 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t10-table-keyed-arrays"
	t11 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t11-table-maps"
	t12 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t12-table-optionals"
	t13 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t13-table-unions-table-arms"
	t14 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t14-table-unions-any-arm"
	t15 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t15-table-packet-types"
	t16 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t16-table-64bit-id-vocab"
	t17 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t17-table-defaults-renames"
	t18 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t18-table-widening-evolution"
	t19 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t19-table-retain-unknown"
	t20 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t20-table-message-form"
	t21 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t21-table-json-read"
	t22 "github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/slots/t22-table-json-write"
	"github.com/mas-bandwidth/schema/v3/ir"
)

var slots = []struct {
	emit    func(*ir.Unit) (feature.Output, error)
	carries func() []string
}{
	{p01.Emit, p01.Carries},
	{p02.Emit, p02.Carries},
	{p03.Emit, p03.Carries},
	{p04.Emit, p04.Carries},
	{p05.Emit, p05.Carries},
	{p06.Emit, p06.Carries},
	{p07.Emit, p07.Carries},
	{p08.Emit, p08.Carries},
	{t01.Emit, t01.Carries},
	{t02.Emit, t02.Carries},
	{t03.Emit, t03.Carries},
	{t04.Emit, t04.Carries},
	{t05.Emit, t05.Carries},
	{t06.Emit, t06.Carries},
	{t07.Emit, t07.Carries},
	{t08.Emit, t08.Carries},
	{t09.Emit, t09.Carries},
	{t10.Emit, t10.Carries},
	{t11.Emit, t11.Carries},
	{t12.Emit, t12.Carries},
	{t13.Emit, t13.Carries},
	{t14.Emit, t14.Carries},
	{t15.Emit, t15.Carries},
	{t16.Emit, t16.Carries},
	{t17.Emit, t17.Carries},
	{t18.Emit, t18.Carries},
	{t19.Emit, t19.Carries},
	{t20.Emit, t20.Carries},
	{t21.Emit, t21.Carries},
	{t22.Emit, t22.Carries},
	{f01.Emit, f01.Carries},
	{f02.Emit, f02.Carries},
	{f03.Emit, f03.Carries},
	{f04.Emit, f04.Carries},
	{f05.Emit, f05.Carries},
	{f06.Emit, f06.Carries},
}

func Carries() []string {
	var keys []string
	seen := map[string]bool{}
	for _, slot := range slots {
		for _, key := range slot.carries() {
			if !seen[key] {
				seen[key] = true
				keys = append(keys, key)
			}
		}
	}
	return keys
}

func emitSlots(u *ir.Unit, out map[string][]byte) (map[ir.Decl]bool, error) {
	complete := map[ir.Decl]bool{}
	for _, slot := range slots {
		result, err := slot.emit(u)
		if err != nil {
			return nil, err
		}
		for name, source := range result.Files {
			if _, exists := out[name]; exists {
				return nil, fmt.Errorf("duplicate generated file %q", name)
			}
			out[name] = source
		}
		for _, d := range result.Complete {
			complete[d] = true
		}
	}
	return complete, nil
}
