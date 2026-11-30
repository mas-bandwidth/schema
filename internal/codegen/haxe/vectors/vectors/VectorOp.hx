// The Haxe leg's serialize-vector runner (docs/PORT-HAXE.md, THE VECTOR
// HARNESS).
package vectors;

// VectorOp answers every vector of one serialize operation. An operation's
// runner is the class vectors.ops.<Camel>Op (bits -> BitsOp, int_relative ->
// IntRelativeOp), found by name at run time: a card adds its operation by
// adding that one file, and Main stays as it is. An operation of the
// standard with no class yet is PENDING, never a pass.
interface VectorOp {
	// run answers one vector: null when it passes, else what failed.
	function run(v:Vector):Null<String>;
}
