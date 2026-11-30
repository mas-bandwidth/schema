package compiler

// zigCarried is every construct the Zig target carries. It starts empty:
// the foundation carries no construct; each card adds its own line in its
// own new file (compiler/carries_zig_<surface>.go) via carryZig.
var zigCarried []string

// carryZig adds a construct to zigCarried; its result exists only so the
// call can initialise a package-level blank variable.
func carryZig(construct string) bool {
	zigCarried = append(zigCarried, construct)
	return true
}

func init() {
	registerCarries("zig", zigCarried...)
}
