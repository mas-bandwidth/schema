package gdscript

// GDScript names (docs/PORT-GDSCRIPT.md, NAMES).
//
// A schema type is an inner class under its own name and a field a member
// under its own (snake_case is GDScript's own member style, so a generated
// value reads like an engine object). The language's keywords are refused by
// the checker, from GDScript's row of the one reserved-word table (SPEC §4.6;
// internal/check/reserved_gdscript.go). Two collisions are the emitter's,
// because no checker row could hold them without refusing the corpus for
// every other target:
//
//   - a CLASS whose name is a Godot global — a built-in Variant type, a
//     native class or a singleton (Input, Node, Vector3, ...) — would hide it,
//     which GDScript refuses; such a class takes a trailing underscore
//     (`Input_`). The functions keep the schema name (NewInput, ReadInput).
//   - a MEMBER whose name is a method or property of Object or RefCounted
//     (get, set, free, ...) would shadow it; it takes a trailing underscore.
//
// godotGlobals is the foundation's list: the built-in types and the native
// classes and singletons the shared corpus is known to meet. The card
// gdscript-native-names completes it from the pinned engine's ClassDB in a
// new file that adds to it from its init.

// ClassName is a type's GDScript class name.
func ClassName(name string) string {
	if godotGlobals[name] {
		return name + "_"
	}
	return name
}

// MemberName is a field's GDScript member name.
func MemberName(name string) string {
	if objectMembers[name] {
		return name + "_"
	}
	return name
}

// AddGodotGlobals adds names to the class-collision set; a card calls it from
// its init.
func AddGodotGlobals(names ...string) {
	for _, n := range names {
		godotGlobals[n] = true
	}
}

var godotGlobals = setOf(
	// the built-in Variant types (Godot 4)
	"Variant", "AABB", "Array", "Basis", "Callable", "Color", "Dictionary",
	"NodePath", "Object", "PackedByteArray", "PackedColorArray",
	"PackedFloat32Array", "PackedFloat64Array", "PackedInt32Array",
	"PackedInt64Array", "PackedStringArray", "PackedVector2Array",
	"PackedVector3Array", "PackedVector4Array", "Plane", "Projection",
	"Quaternion", "RID", "Rect2", "Rect2i", "Signal", "String", "StringName",
	"Transform2D", "Transform3D", "Vector2", "Vector2i", "Vector3", "Vector3i",
	"Vector4", "Vector4i",
	// the global scopes and the singletons a script can name bare
	"GDScript", "GlobalScope", "Engine", "OS", "Time", "Input", "InputMap",
	"ClassDB", "ResourceLoader", "ResourceSaver", "ProjectSettings", "IP",
	"JSON", "Marshalls", "Performance", "TranslationServer", "DisplayServer",
	"RenderingServer", "PhysicsServer2D", "PhysicsServer3D", "AudioServer",
	"NavigationServer2D", "NavigationServer3D", "XRServer", "ThemeDB",
	"EngineDebugger", "Geometry2D", "Geometry3D", "TextServerManager",
	"WorkerThreadPool", "CameraServer",
	// native classes a game schema is likely to name
	"Node", "Node2D", "Node3D", "RefCounted", "Resource", "Script",
	"Timer", "Camera2D", "Camera3D", "Sprite2D", "Sprite3D", "Area2D",
	"Area3D", "RigidBody2D", "RigidBody3D", "Mesh", "Material", "Texture",
	"Image", "Shape2D", "Shape3D", "Thread", "Mutex", "Semaphore", "File",
	"FileAccess", "DirAccess", "Tween", "Animation", "Environment", "World2D",
	"World3D", "Viewport", "Window", "Control", "Label", "Button", "Font",
	"Theme", "Curve", "Gradient", "Skeleton3D", "Light3D", "Path2D", "Path3D",
	"Marker2D", "Marker3D", "Joint2D", "Joint3D", "PhysicsBody2D",
	"PhysicsBody3D", "Input", "InputEvent", "MainLoop", "SceneTree",
	"HTTPRequest", "PacketPeer", "StreamPeer", "Crypto", "HashingContext",
	"RandomNumberGenerator", "Expression", "Callable", "Signal",
)

var objectMembers = setOf(
	// Object
	"add_user_signal", "call", "call_deferred", "callv", "can_translate_messages",
	"cancel_free", "connect", "disconnect", "emit_signal", "free", "get",
	"get_class", "get_incoming_connections", "get_indexed", "get_instance_id",
	"get_meta", "get_meta_list", "get_method_argument_count", "get_method_list",
	"get_property_list", "get_script", "get_signal_connection_list",
	"get_signal_list", "has_meta", "has_method", "has_signal", "has_user_signal",
	"is_blocking_signals", "is_class", "is_connected", "is_queued_for_deletion",
	"notification", "notify_property_list_changed", "property_can_revert",
	"property_get_revert", "remove_meta", "set", "set_block_signals",
	"set_deferred", "set_indexed", "set_message_translation", "set_meta",
	"set_script", "to_string", "tr", "tr_n", "script",
	// RefCounted
	"get_reference_count", "init_ref", "reference", "unreference",
	// the virtuals a member would shadow
	"_init", "_get", "_set", "_notification", "_to_string",
	"_get_property_list", "_property_can_revert", "_property_get_revert",
)

func setOf(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}
