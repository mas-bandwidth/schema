# Strict UTF-8 (docs/PORT-GDSCRIPT.md, THE RUNTIME): Unicode Table 3-7, every
# overlong form, encoded surrogate, code point past U+10FFFF, truncated
# sequence, stray continuation byte and never-used byte refused, and a zero
# byte refused first, as its own rule (STANDARD.md, string; SPEC.md §4.7;
# docs/SPEC-TABLES.md §3, ILL-FORMED TEXT). Nothing is normalized: a
# well-formed payload is accepted as the bytes it is.
extends RefCounted


# check answers "" for a well-formed payload with no zero byte, else the
# reason: "embedded_nul" (checked over the whole payload before the encoding)
# or "invalid_utf8".
static func check(b: PackedByteArray, start: int = 0, count: int = -1) -> String:
	var end := b.size() if count < 0 else start + count
	for i in range(start, end):
		if b[i] == 0:
			return "embedded_nul"
	var i := start
	while i < end:
		var c := b[i]
		if c < 0x80:
			i += 1
			continue
		var need := 0
		var lo := 0x80
		var hi := 0xBF
		if c >= 0xC2 and c <= 0xDF:
			need = 1
		elif c == 0xE0:
			need = 2
			lo = 0xA0
		elif (c >= 0xE1 and c <= 0xEC) or c == 0xEE or c == 0xEF:
			need = 2
		elif c == 0xED:
			need = 2
			hi = 0x9F
		elif c == 0xF0:
			need = 3
			lo = 0x90
		elif c >= 0xF1 and c <= 0xF3:
			need = 3
		elif c == 0xF4:
			need = 3
			hi = 0x8F
		else:
			return "invalid_utf8"
		if i + 1 + need > end:
			return "invalid_utf8"
		var b1 := b[i + 1]
		if b1 < lo or b1 > hi:
			return "invalid_utf8"
		for k in range(2, need + 1):
			var bk := b[i + k]
			if bk < 0x80 or bk > 0xBF:
				return "invalid_utf8"
		i += need + 1
	return ""
