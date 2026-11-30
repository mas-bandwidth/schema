// serialize `bits` (and its uint8/16/32/64 aliases): STANDARD.md "bits".
package vectors.ops;

import haxe.Int64;
import vectors.Check;
import vectors.Vector;

class BitsOp implements vectors.VectorOp {
	public function new() {}

	public function run(v:Vector):Null<String> {
		var bits = v.paramInt("bits");
		var r = v.reader();
		var got = r.readBits64(bits);
		return Check.read(v, r, () -> {
			var want = Vector.parseInt64(v.expect);
			return got == want ? null : 'decoded ${Int64.toStr(got)}, want ${v.expect}';
		}, w -> w.writeBits64(got, bits));
	}
}
