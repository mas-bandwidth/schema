// serialize `float`: STANDARD.md "float". The decoded value is compared as
// its bit pattern, and the canonical write goes through the Float value (not
// the pattern), so -0 and every subnormal must survive Haxe's Float.
package vectors.ops;

import haxe.io.FPHelper;
import vectors.Check;
import vectors.Vector;

class FloatOp implements vectors.VectorOp {
	public function new() {}

	public function run(v:Vector):Null<String> {
		var r = v.reader();
		var got = r.readFloat();
		return Check.read(v, r, () -> {
			var bits = FPHelper.floatToI32(got);
			var want = Vector.parseInt64(v.expect).low;
			return bits == want ? null : 'decoded bits ${StringTools.hex(bits, 8)}, want ${v.expect}';
		}, w -> w.writeFloat(got));
	}
}
