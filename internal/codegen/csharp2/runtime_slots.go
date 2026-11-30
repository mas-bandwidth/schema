package csharp2

import "embed"

// runtimeSlotFS holds the pre-wired runtime slot stubs (runtime/slot_<slot>.cs).
// [Generate] emits each one into the unit beside Schema.cs so an emitted unit
// always compiles the full runtime surface even before a slot is implemented.
//
//go:embed runtime/*.cs
var runtimeSlotFS embed.FS
