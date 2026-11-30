package goose2

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed runtime/*.goose
var runtimeSlotFiles embed.FS

// runtimeSlotSource returns the 36 slot runtime stubs (runtime/slot_<slot>.goose)
// concatenated in filename order, each followed by a blank line. It is appended
// to the runtime core by [Runtime], so an emitted unit carries every slot's
// runtime module even at base, when none of them declares a helper yet.
func runtimeSlotSource() string {
	entries, err := fs.ReadDir(runtimeSlotFiles, "runtime")
	if err != nil {
		return ""
	}
	var b strings.Builder
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := runtimeSlotFiles.ReadFile("runtime/" + e.Name())
		if err != nil {
			continue
		}
		b.Write(data)
		if len(data) == 0 || data[len(data)-1] != '\n' {
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
	}
	return b.String()
}
