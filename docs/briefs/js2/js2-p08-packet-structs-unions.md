# js2-p08-packet-structs-unions

tier: pro
PATHS: internal/codegen/js2/slot_p08-packet-structs-unions.go, internal/codegen/js2/runtime/slot_p08-packet-structs-unions.mjs, internal/codegen/js2/slot_p08-packet-structs-unions_test.go, compiler/carries_js2_p08-packet-structs-unions.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=p08-packet-structs-unions surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_p08-packet-structs-unions.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_p08-packet-structs-unions.mjs` — the runtime module;
- `internal/codegen/js2/slot_p08-packet-structs-unions_test.go` — the Go test;
- `compiler/carries_js2_p08-packet-structs-unions.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC.md` §4.8 (unions); `docs/PACKET-WIRE-ALGORITHM.md` §2.2 (WRITE_ITEM if/else), §2.6 (union, write), §3.1 (READ_ITEM), §3.5 (union, read), §6. The contract this slot owes:

- Nested type reads/writes in place at the current bit offset.
- `if`/`else`: branch costs no bits; reader reads taken side and ZEROES the other recursively.
- Union: tag via `PUT_RANGED` in `bits_required(0,variant_count)` (None=0), then only the selected arm; void arm = tag alone; empty union zero bits.
- Read: tag above count refuses; selected arm constructed with declared defaults on EVERY selection; unselected arms not rewritten.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `p08-packet-structs-unions`:

- `internal/codegen/js2/slot_p08-packet-structs-unions.go` — implement the `P08PacketStructsUnions` hook `slotP08PacketStructsUnions`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_p08-packet-structs-unions.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_p08-packet-structs-unions_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_p08-packet-structs-unions.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `examples/Wire.schema`; `testdata/wire/probecollider.bin`; `examples/ArmDefaults.schema` (byte `0x51`); `rigidbody_at_rest`/`moving` `if` present.

Positive round-trip: Emit `examples/Wire.schema`, write and read `probecollider` (nested struct, union) byte-for-byte; `ArmDefaults` writes byte `0x51` with defaults on the selected arm.

Refusals: union tag `variant_count+1`; untaken if-side must read zeroes.

NegativeControl: Set a union tag one above the count in `t.TempDir()` copy; refused. `TestSlot_Js2_P08PacketStructsUnionsNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Packet structs and unions: nested types read/write in place at the current bit offset; `if`/`else` costs no bits and the reader zeroes the untaken side; a union writes its ranged tag then only the selected arm, with declared defaults on every selection and a tag above the count refusing.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
