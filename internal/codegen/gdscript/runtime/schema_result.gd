# The result every GDScript entry point answers (docs/PORT-GDSCRIPT.md, THE
# RUNTIME): ok with a value, Refused (the bytes, or the stream, refused for a
# named reason) or InvalidValue (a value handed to a writer is outside its
# declaration). Nothing in the runtime throws; GDScript has no exceptions, and
# a refusal is a value.
extends RefCounted

const OK := 0
const REFUSED := 1
const INVALID_VALUE := 2

var status: int = OK
var reason: String = ""
var value: Variant = null


static func ok(v: Variant = null) -> Variant:
	var r = new()
	r.value = v
	return r


static func refused(why: String) -> Variant:
	var r = new()
	r.status = REFUSED
	r.reason = why
	return r


static func invalid(why: String) -> Variant:
	var r = new()
	r.status = INVALID_VALUE
	r.reason = why
	return r


func is_ok() -> bool:
	return status == OK


func _to_string() -> String:
	match status:
		OK:
			return "ok"
		REFUSED:
			return "refused: " + reason
	return "invalid value: " + reason
