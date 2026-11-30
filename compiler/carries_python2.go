//go:build schema_leg_python2

package compiler

// The python2 port's carry registration. Per-slot
// compiler/carries_python2_<slot>.go files call registerCarried to add one
// tagged feature at a time, beside this one registration.
func init() {
	registerCarries("python2")
}
