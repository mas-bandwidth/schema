// serialize `int` (ranged, the uint32 domain): STANDARD.md "int (ranged)".
package vectors.ops;

import vectors.Check;
import vectors.Vector;

class IntOp implements vectors.VectorOp {
	public function new() {}

	public function run(v:Vector):Null<String> {
		var min = v.paramInt("min");
		var max = v.paramInt("max");
		var r = v.reader();
		var got = r.readInt(min, max);
		return Check.read(v, r, () -> Std.string(got) == v.expect ? null : 'decoded $got, want ${v.expect}', w -> w.writeInt(got, min, max));
	}
}
