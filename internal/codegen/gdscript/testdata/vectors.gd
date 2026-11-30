# The serialize conformance runner for the GDScript runtime
# (docs/PORT-GDSCRIPT.md, THE HARNESS; third_party/serialize.py/STANDARD.md,
# "The conformance corpus" and "What a runner checks").
#
# It discovers every inputs/*.txt vector file (the shared corpus, copied in by
# TestGDScriptSerializeVectors) and runs every record. For an accepted record
# it requires the decoded value and the bits consumed, and with `writer
# canonical` the bytes a writer emits for that value; for a refused record the
# refusal, its stated reason, and the stream terminal (a further read refuses,
# consumes nothing); for `measure_at_least` a measure of at least that many
# bits.
#
# An operation is run by its ADAPTER: the foundation's (below) for bits, bool,
# align, int, int64, float, double, bytes and end, and a slot's for the rest,
# from that slot's runtime vector_ops() (runtime/schema_slots.gd). A record
# whose operation belongs to a slot that has not landed is PENDING, naming the
# slot; an operation no adapter and no slot claims is FAIL (the corpus's
# unknown-operation control). One line per record on stdout:
#
#     PASS <name> | FAIL <name> <why> | PENDING <name> <slot>
#
# then `SUMMARY pass=<n> fail=<n> pending=<n>`. The exit status is 1 when any
# record failed or no record ran.
#
# An adapter is a Dictionary of Callables:
#   "params":  func(args: PackedStringArray) -> Dictionary   a sequence step's
#              arguments as the record's params
#   "read":    func(r, p: Dictionary) -> Variant             the decoded value
#   "match":   func(value, text: String) -> bool             value against the
#              record's expect text (a sequence step's own entry)
#   "write":   func(w, p: Dictionary, text: String) -> bool  write the value
#              the expect text states
#   "measure": func(p: Dictionary) -> int                    worst-case bits
extends SceneTree

const Reader = preload("res://schema_bit_reader.gd")
const Writer = preload("res://schema_bit_writer.gd")
const Slots = preload("res://schema_slots.gd")

const M32 := 0xFFFFFFFF

# the operations a slot carries, so a missing adapter is PENDING and not FAIL
const SLOT_OF := {
	"uint128": "p05-int128-fixed",
	"int128": "p05-int128-fixed",
	"fixed": "p05-int128-fixed",
	"compressed_float": "p04-floats-compressed",
	"int_relative": "p03-ranged-int",
	"string": "p06-strings-bytes",
}

var ops := {}


func _init() -> void:
	_foundation_ops()
	for id in Slots.SLOTS:
		var more: Dictionary = Slots.SLOTS[id].vector_ops()
		for op in more:
			ops[op] = more[op]
	var files := DirAccess.get_files_at("res://inputs")
	var names: Array = Array(files)
	names.sort()
	var npass := 0
	var nfail := 0
	var npend := 0
	for f in names:
		if not f.ends_with(".txt"):
			continue
		for rec in _parse(FileAccess.get_file_as_string("res://inputs/" + f)):
			var res := _run(rec)
			print(res)
			if res.begins_with("PASS"):
				npass += 1
			elif res.begins_with("PENDING"):
				npend += 1
			else:
				nfail += 1
	print("SUMMARY pass=%d fail=%d pending=%d" % [npass, nfail, npend])
	quit(1 if nfail > 0 or npass + npend == 0 else 0)


# ---- the vector format ----

func _parse(text: String) -> Array:
	var out := []
	var rec := {}
	for raw in text.split("\n"):
		var line := raw.strip_edges(false, true)
		if line.begins_with("#"):
			continue
		if line.strip_edges() == "":
			if not rec.is_empty():
				out.append(rec)
				rec = {}
			continue
		var sp := line.find(" ")
		var key := line if sp < 0 else line.substr(0, sp)
		var val := "" if sp < 0 else line.substr(sp + 1)
		if key == "param":
			var eq := val.find("=")
			var pk := val.substr(0, eq).strip_edges()
			var pv := val.substr(eq + 1).strip_edges()
			if pk == "step":
				if not rec.has("steps"):
					rec["steps"] = []
				rec["steps"].append(pv)
			else:
				if not rec.has("params"):
					rec["params"] = {}
				rec["params"][pk] = pv
		else:
			rec[key] = val
	if not rec.is_empty():
		out.append(rec)
	return out


func _hex_bytes(s: String) -> PackedByteArray:
	var out := PackedByteArray()
	for tok in s.split(" ", false):
		out.append(tok.hex_to_int())
	return out


# parse_int reads a signed decimal or 0x hexadecimal integer modulo 2^64, as
# its 64-bit pattern, in 32-bit limbs so nothing overflows.
static func parse_int(s: String) -> int:
	s = s.strip_edges()
	var neg := s.begins_with("-")
	if neg or s.begins_with("+"):
		s = s.substr(1)
	var lo := 0
	var hi := 0
	if s.begins_with("0x") or s.begins_with("0X"):
		for c in s.substr(2):
			var d := ("0x" + c).hex_to_int()
			hi = ((hi << 4) | (lo >> 28)) & M32
			lo = ((lo << 4) | d) & M32
	else:
		for c in s:
			var d := c.unicode_at(0) - 48
			lo = lo * 10 + d
			var carry := lo >> 32
			lo &= M32
			hi = (hi * 10 + carry) & M32
	var v := (hi << 32) | lo
	if neg:
		v = Reader.add64(~v, 1)
	return v


# ---- one record ----

func _pending(rec: Dictionary) -> String:
	var opnames := []
	if rec.get("operation") == "sequence":
		for st in rec.get("steps", []):
			opnames.append(st.split(" ")[0])
	else:
		opnames.append(rec.get("operation", ""))
	for op in opnames:
		if op in ["object", "reject"] or ops.has(op):
			continue
		if SLOT_OF.has(op):
			return SLOT_OF[op]
		return "?" + op
	return ""


func _run(rec: Dictionary) -> String:
	var name: String = rec.get("name", "?")
	var pend := _pending(rec)
	if pend.begins_with("?"):
		return "FAIL %s no adapter for operation %s" % [name, pend.substr(1)]
	if pend != "":
		return "PENDING %s %s" % [name, pend]
	var steps := []
	if rec.get("operation") == "sequence":
		for st in rec["steps"]:
			var parts: PackedStringArray = st.split(" ", false)
			var op := parts[0]
			var p := {}
			if op != "object" and op != "reject":
				p = ops[op]["params"].call(parts.slice(1))
			steps.append({"op": op, "p": p})
	else:
		steps.append({"op": rec["operation"], "p": rec.get("params", {})})
	var expect: String = rec.get("expect", "")
	var data := _hex_bytes(rec.get("bytes", ""))
	var sequence: bool = rec.get("operation") == "sequence"
	var texts := []
	if expect.begins_with("value =") or expect.begins_with("bits ="):
		var body := expect.substr(expect.find("=") + 1).strip_edges()
		texts = Array(body.split(" | ")) if sequence else [body]
		for i in texts.size():
			texts[i] = texts[i].strip_edges()

	# read
	var r := Reader.new(data)
	var at_failure := -1
	for i in steps.size():
		var s: Dictionary = steps[i]
		var pre: int = int(s["p"].get("preceding_bits", "0"))
		var v: Variant = null
		if s["op"] == "reject":
			r.reject()
		elif s["op"] == "object":
			pass
		else:
			if pre > 0:
				r.read_bits(pre)
			v = ops[s["op"]]["read"].call(r, s["p"])
		if r.failed and at_failure < 0:
			at_failure = r.bit_index
		if not r.failed and texts.size() > i and texts[i] != "-":
			if not ops[s["op"]]["match"].call(v, texts[i]):
				return "FAIL %s step %d read %s, want %s" % [name, i, str(v), texts[i]]

	if expect.begins_with("refused"):
		var want := expect.substr(8).strip_edges()
		if not r.failed:
			return "FAIL %s accepted, want refused %s" % [name, want]
		if r.reason != want:
			return "FAIL %s refused %s, want %s" % [name, r.reason, want]
		var before := r.bit_index
		r.read_bits(1)
		r.read_align()
		if not r.failed or r.bit_index != before or before != at_failure or r.reason != want:
			return "FAIL %s refusal not terminal" % name
		return "PASS " + name
	if r.failed:
		return "FAIL %s refused %s, want accepted" % [name, r.reason]
	if rec.has("consumed") and r.bit_index != int(rec["consumed"]):
		return "FAIL %s consumed %d bits, want %s" % [name, r.bit_index, rec["consumed"]]

	# measure
	if rec.has("measure_at_least"):
		var total := 0
		for s in steps:
			if s["op"] != "object" and s["op"] != "reject":
				total += int(s["p"].get("preceding_bits", "0")) + ops[s["op"]]["measure"].call(s["p"])
		if total < int(rec["measure_at_least"]):
			return "FAIL %s measured %d bits, want at least %s" % [name, total, rec["measure_at_least"]]

	# write
	if rec.get("writer", "") == "canonical":
		var w := Writer.new()
		for i in steps.size():
			var s: Dictionary = steps[i]
			if s["op"] == "object" or s["op"] == "reject":
				continue
			var pre: int = int(s["p"].get("preceding_bits", "0"))
			if pre > 0:
				var rr := Reader.new(data)
				w.write_bits(rr.read_bits(pre), pre)
			var text: String = texts[i] if texts.size() > i else "-"
			if not ops[s["op"]]["write"].call(w, s["p"], text):
				return "FAIL %s writer refused step %d: %s" % [name, i, w.reason]
		var got := w.finish()
		if got != data:
			return "FAIL %s writer wrote %s, want %s" % [name, got.hex_encode(), data.hex_encode()]
	return "PASS " + name


# ---- the foundation's adapters ----

func _foundation_ops() -> void:
	var as_int := func(v: Variant, text: String) -> bool: return typeof(v) == TYPE_INT and v == parse_int(text)
	ops["bits"] = {
		"params": func(a: PackedStringArray) -> Dictionary: return {"bits": a[0]},
		"read": func(r: Variant, p: Dictionary) -> Variant: return r.read_bits(int(p["bits"])),
		"match": as_int,
		"write": func(w: Variant, p: Dictionary, t: String) -> bool: return w.write_bits(parse_int(t), int(p["bits"])),
		"measure": func(p: Dictionary) -> int: return int(p["bits"]),
	}
	ops["bool"] = {
		"params": func(_a: PackedStringArray) -> Dictionary: return {},
		"read": func(r: Variant, _p: Dictionary) -> Variant: return r.read_bool(),
		"match": func(v: Variant, t: String) -> bool: return typeof(v) == TYPE_BOOL and v == (t == "true"),
		"write": func(w: Variant, _p: Dictionary, t: String) -> bool: return w.write_bool(t == "true"),
		"measure": func(_p: Dictionary) -> int: return 1,
	}
	ops["align"] = {
		"params": func(_a: PackedStringArray) -> Dictionary: return {},
		"read": func(r: Variant, _p: Dictionary) -> Variant: return 0 if r.read_align() else -1,
		"match": as_int,
		"write": func(w: Variant, _p: Dictionary, _t: String) -> bool: return w.write_align(),
		"measure": func(_p: Dictionary) -> int: return 7,
	}
	ops["end"] = {
		"params": func(_a: PackedStringArray) -> Dictionary: return {},
		"read": func(r: Variant, _p: Dictionary) -> Variant: return 0 if r.read_end() else -1,
		"match": as_int,
		"write": func(_w: Variant, _p: Dictionary, _t: String) -> bool: return true,
		"measure": func(_p: Dictionary) -> int: return 0,
	}
	ops["int"] = {
		"params": func(a: PackedStringArray) -> Dictionary: return {"min": a[0], "max": a[1]},
		"read": func(r: Variant, p: Dictionary) -> Variant: return r.read_int(parse_int(p["min"]), parse_int(p["max"])),
		"match": as_int,
		"write": func(w: Variant, p: Dictionary, t: String) -> bool: return w.write_int(parse_int(t), parse_int(p["min"]), parse_int(p["max"])),
		"measure": func(p: Dictionary) -> int: return Reader.bit_length(parse_int(p["max"]) - parse_int(p["min"])),
	}
	ops["int64"] = {
		"params": func(a: PackedStringArray) -> Dictionary: return {"min": a[0], "max": a[1]},
		"read": func(r: Variant, p: Dictionary) -> Variant: return r.read_int64(parse_int(p["min"]), parse_int(p["max"])),
		"match": as_int,
		"write": func(w: Variant, p: Dictionary, t: String) -> bool: return w.write_int64(parse_int(t), parse_int(p["min"]), parse_int(p["max"])),
		"measure": func(p: Dictionary) -> int: return Reader.bit_length(Reader.sub64(parse_int(p["max"]), parse_int(p["min"]))),
	}
	# a float's value is compared and written as its bit pattern: the read
	# answers the float, the adapter turns it back into bits through the
	# writer's own conversion, so a flushed or re-signed value cannot pass
	_scratch.resize(8)
	ops["float"] = {
		"params": func(_a: PackedStringArray) -> Dictionary: return {},
		"read": func(r: Variant, _p: Dictionary) -> Variant: return r.read_float(),
		"match": _float_match,
		"write": _float_write,
		"measure": func(_p: Dictionary) -> int: return 32,
	}
	ops["double"] = {
		"params": func(_a: PackedStringArray) -> Dictionary: return {},
		"read": func(r: Variant, _p: Dictionary) -> Variant: return r.read_double(),
		"match": _double_match,
		"write": _double_write,
		"measure": func(_p: Dictionary) -> int: return 64,
	}
	ops["bytes"] = {
		"params": func(a: PackedStringArray) -> Dictionary: return {"count": a[0]},
		"read": func(r: Variant, p: Dictionary) -> Variant: return r.read_bytes(int(p["count"])),
		"match": func(v: Variant, t: String) -> bool: return typeof(v) == TYPE_PACKED_BYTE_ARRAY and v == _hex_bytes(t),
		"write": func(w: Variant, p: Dictionary, t: String) -> bool: return w.write_bytes(_hex_bytes(t), int(p["count"])),
		"measure": func(p: Dictionary) -> int: return 7 + 8 * int(p["count"]),
	}


var _scratch := PackedByteArray()


func _float_match(v: Variant, t: String) -> bool:
	if typeof(v) != TYPE_FLOAT:
		return false
	_scratch.encode_float(0, v)
	return _scratch.decode_u32(0) == parse_int(t)


func _float_write(w: Variant, _p: Dictionary, t: String) -> bool:
	_scratch.encode_u32(0, parse_int(t))
	return w.write_float(_scratch.decode_float(0))


func _double_match(v: Variant, t: String) -> bool:
	if typeof(v) != TYPE_FLOAT:
		return false
	_scratch.encode_double(0, v)
	return _scratch.decode_s64(0) == parse_int(t)


func _double_write(w: Variant, _p: Dictionary, t: String) -> bool:
	_scratch.encode_s64(0, parse_int(t))
	return w.write_double(_scratch.decode_double(0))
