// serialize `bool`: STANDARD.md "bool".
package vectors.ops;

import vectors.Check;
import vectors.Vector;

class BoolOp implements vectors.VectorOp {
	public function new() {}

	public function run(v:Vector):Null<String> {
		var r = v.reader();
		var got = r.readBool();
		return Check.read(v, r, () -> Std.string(got) == v.expect ? null : 'decoded $got, want ${v.expect}', w -> w.writeBool(got));
	}
}
