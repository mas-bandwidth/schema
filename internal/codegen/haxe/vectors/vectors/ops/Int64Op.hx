// serialize `int64` (ranged, the uint64 domain): STANDARD.md "int64 (ranged)".
package vectors.ops;

import haxe.Int64;
import vectors.Check;
import vectors.Vector;

class Int64Op implements vectors.VectorOp {
	public function new() {}

	public function run(v:Vector):Null<String> {
		var min = v.paramInt64("min");
		var max = v.paramInt64("max");
		var r = v.reader();
		var got = r.readInt64(min, max);
		return Check.read(v, r, () -> got == Vector.parseInt64(v.expect) ? null : 'decoded ${Int64.toStr(got)}, want ${v.expect}',
			w -> w.writeInt64(got, min, max));
	}
}
