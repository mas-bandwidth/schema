# js2-p06-strings-bytes

tier: pro
PATHS: internal/codegen/js2/slot_p06-strings-bytes.go, internal/codegen/js2/runtime/slot_p06-strings-bytes.mjs, internal/codegen/js2/slot_p06-strings-bytes_test.go, compiler/carries_js2_p06-strings-bytes.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=p06-strings-bytes surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_p06-strings-bytes.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_p06-strings-bytes.mjs` — the runtime module;
- `internal/codegen/js2/slot_p06-strings-bytes_test.go` — the Go test;
- `compiler/carries_js2_p06-strings-bytes.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC.md` §4.3, §5 (trust model / write contract); `docs/PACKET-WIRE-ALGORITHM.md` §1.3 (BYTES), §2.4 (WRITE_SCALAR), §3.3 (READ_FIELD/READ_SCALAR), §3.6 (`string(N)` content), §6. The contract this slot owes:

- `string(N)`/`bytes(N)`: `PUT_RANGED(length,0,N)` then `PUT_BYTES` with `ALIGN` inside the primitive; length 0 still aligns.
- Bulk `[N]uint8` only at a proven byte boundary; counted arrays never bulk.
- Read: length outside `[0,N]` refuses; string then interior-0x00 check, then UTF-8 Table 3-7 (overlongs, surrogates, `>10FFFF`, `0xFE`/`0xFF` refuse). bytes: neither check.
- Tail past used length never rewritten.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `p06-strings-bytes`:

- `internal/codegen/js2/slot_p06-strings-bytes.go` — implement the `P06StringsBytes` hook `slotP06StringsBytes`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_p06-strings-bytes.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_p06-strings-bytes_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_p06-strings-bytes.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `examples/Wire.schema`; `testdata/wire/chat.bin/.bits`; §6.4 `string.txt` (thirteen refusals) + `bytes.txt`.

Positive round-trip: Emit `examples/Wire.schema`, write and read `chat.bin` string/bytes, and assert byte-for-byte against the pinned `.bits`; a length-0 field still aligns.

Refusals: interior 0x00 in used bytes; overlong UTF-8 `0xC0 0xAF`; length one above `N`.

NegativeControl: Insert `0x00` into used string bytes in `t.TempDir()` copy; refused as interior null. `TestSlot_Js2_P06StringsBytesNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Strings and bytes: `string(N)`/`bytes(N)` write a ranged length then the bytes with `ALIGN` inside the primitive. A string read checks the length bound, then interior `0x00`, then UTF-8 validity (overlongs, surrogates, `>10FFFF`, `0xFE`/`0xFF`); `bytes` gets neither check.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
