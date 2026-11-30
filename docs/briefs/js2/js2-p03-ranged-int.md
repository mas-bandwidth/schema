# js2-p03-ranged-int

tier: pro
PATHS: internal/codegen/js2/slot_p03-ranged-int.go, internal/codegen/js2/runtime/slot_p03-ranged-int.mjs, internal/codegen/js2/slot_p03-ranged-int_test.go, compiler/carries_js2_p03-ranged-int.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P03RangedInt(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P03RangedInt(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=p03-ranged-int surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_p03-ranged-int.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_p03-ranged-int.mjs` — the runtime module;
- `internal/codegen/js2/slot_p03-ranged-int_test.go` — the Go test;
- `compiler/carries_js2_p03-ranged-int.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.1 (bits_required), §2.4 (WRITE_SCALAR PUT_RANGED), §3.2 (GET_RANGED), §6. The contract this slot owes:

- `bits_required = 0` iff `min==max` else `bitlen(max-min)`, in the range's own width.
- Write offset = `unsigned(value)-unsigned(min)` via `PUT_GROUPS32`, low group first.
- Read refuses iff offset `> unsigned(max)-unsigned(min)`; reject, never clamp.
- Unsigned domain end to end (ranges crossing zero, spans `> 2^31`). Degenerate range: zero bits, failed stream still refuses.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `p03-ranged-int`:

- `internal/codegen/js2/slot_p03-ranged-int.go` — implement the `P03RangedInt` hook `slotP03RangedInt`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_p03-ranged-int.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_p03-ranged-int_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_p03-ranged-int.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `testdata/wire/bench_ints.bin/.bits`; `examples/Types.schema`; `examples/Degenerate.schema`.

Positive round-trip: Emit `examples/Types.schema`, write and read the `bench_ints` ranged ints, and assert byte-for-byte against the pinned `.bits`; the degenerate zero-bit range round-trips as zero bits.

Refusals: all-ones offset above the span; ranged count outside `[Min,N]`.

NegativeControl: Set every bit of a small ranged field (offset above span) in `t.TempDir()` copy; read must refuse. `TestSlot_Js2_P03RangedIntNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Ranged integers: `bits_required` is `0` when `min==max`, else `bitlen(max-min)`; the write offset is the unsigned delta from `min`; the read refuses an offset above the span and never clamps. The domain is unsigned end to end, including ranges that cross zero.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
