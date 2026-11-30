// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;
import haxe.io.BytesBuffer;

// Form3 is the FIXED FORM's frame (docs/SPEC-TABLES.md §3.4,
// docs/FIXED-FORM-ALGORITHM.md): the sixteen-byte header — the form byte
// `3`, seven reserved bytes written zero, the layout's eight-byte hash,
// little-endian — then the record. The layout, its hash and the record are
// card f01's (Slots: layoutHash, saveRecord, loadRecord); the frame owns the
// header and its refusals.
class Form3 {
	public static inline final FORM = 3;
	public static inline final HEADER = 16;

	public static function save(td:TableDesc, v:Dynamic):Bytes {
		var hash = Slots.layoutHash(td);
		var record = Slots.saveRecord(td, v);
		var b = new BytesBuffer();
		b.addByte(FORM);
		for (_ in 0...7)
			b.addByte(0);
		b.addInt32(hash.low);
		b.addInt32(hash.high);
		b.addBytes(record, 0, record.length);
		return b.getBytes();
	}

	public static function load(td:TableDesc, data:Bytes, report:LoadReport):Dynamic {
		var refuse = (reason:String, detail:String) -> {
			if (report.refused == null)
				report.refused = new Refused(reason, null, detail);
			return null;
		};
		if (data.length < 1)
			return refuse("truncated", "an empty file");
		if (data.get(0) != FORM)
			return refuse("newer_form", "form byte " + data.get(0) + " is not the fixed form");
		if (data.length < HEADER)
			return refuse("truncated", "a header shorter than " + HEADER + " bytes");
		for (i in 1...8)
			if (data.get(i) != 0)
				return refuse("reserved_not_zero", "header byte " + i + " is not zero");
		var hash = Int64.make(data.getInt32(12), data.getInt32(8));
		return Slots.loadRecord(td, hash, data, HEADER, report);
	}
}
