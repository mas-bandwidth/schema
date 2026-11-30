// Generator hook for t20-table-message-form.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t20-table-message-form.kt
var nativeT20TableMessageForm string

func emitT20TableMessageForm(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT20TableMessageForm() []string { return nil }
