// serialize `end` on an empty object: STANDARD.md "end". The `end` steps
// inside a sequence are the sequence runner's (card haxe-vectors-sequence).
package vectors.ops;

import vectors.Check;
import vectors.Vector;

class EndOp implements vectors.VectorOp {
	public function new() {}

	public function run(v:Vector):Null<String> {
		var r = v.reader();
		r.end();
		return Check.read(v, r, () -> v.expect == "0" ? null : 'end has no value, the vector expects ${v.expect}', w -> {});
	}
}
