// serialize `double`: STANDARD.md "double", compared as the bit pattern and
// written back through the Float value.
package vectors.ops;

import haxe.Int64;
import haxe.io.FPHelper;
import vectors.Check;
import vectors.Vector;

class DoubleOp implements vectors.VectorOp {
	public function new() {}

	public function run(v:Vector):Null<String> {
		var r = v.reader();
		var got = r.readDouble();
		return Check.read(v, r, () -> {
			var bits = FPHelper.doubleToI64(got);
			return bits == Vector.parseInt64(v.expect) ? null : 'decoded bits ${StringTools.hex(bits.high, 8)}${StringTools.hex(bits.low, 8)}, want ${v.expect}';
		}, w -> w.writeDouble(got));
	}
}
