package compiler

// odinCarried is every construct the Odin target carries. It starts empty:
// the foundation carries no construct; each card adds its own line in its
// own new file (compiler/carries_odin_<surface>.go) via carryOdin.
var odinCarried []string

// carryOdin adds a construct to odinCarried; its result exists only so the
// call can initialise a package-level blank variable.
func carryOdin(construct string) bool {
	odinCarried = append(odinCarried, construct)
	return true
}

func init() {
	registerCarries("odin", odinCarried...)
}
