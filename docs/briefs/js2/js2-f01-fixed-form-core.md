# js2-f01-fixed-form-core

tier: pro
PATHS: internal/codegen/js2/slot_f01-fixed-form-core.go, internal/codegen/js2/runtime/slot_f01-fixed-form-core.mjs, internal/codegen/js2/slot_f01-fixed-form-core_test.go, compiler/carries_js2_f01-fixed-form-core.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=f01-fixed-form-core surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_f01-fixed-form-core.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_f01-fixed-form-core.mjs` — the runtime module;
- `internal/codegen/js2/slot_f01-fixed-form-core_test.go` — the Go test;
- `compiler/carries_js2_f01-fixed-form-core.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/FIXED-FORM-ALGORITHM.md` §1–§4 (the pre-order layout and the closed kind set, the form byte `3` and the framings, the record as declared storage image in declared order, and the one reader path — plan, prefill, run, scatter, bounds), and §2 framings. The contract this slot owes:

- Fixed layout: fields at settled offsets in layout order through the fixed frame skeleton.
- Layout identity from the unit's lock/lineage, never from wire bytes; unheld layouts refuse.
- This slot is the base the other fixed slots build on.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `f01-fixed-form-core`:

- `internal/codegen/js2/slot_f01-fixed-form-core.go` — implement the `F01FixedFormCore` hook `slotF01FixedFormCore`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_f01-fixed-form-core.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_f01-fixed-form-core_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_f01-fixed-form-core.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `internal/fixedvector` vectors; `tables/block` fixed instances.

Positive round-trip: Emit a minimal fixed unit, run `<Name>FixedSave` (form byte `3`) then `<Name>FixedLoad`'s one-path read, and assert a byte-for-byte round trip against the pinned fixed-instance dump.

Refusals: layout identity not in lock; frame truncated one byte.

NegativeControl: Truncate a fixed frame in `t.TempDir()` copy; refused, never zero-filled. `TestSlot_Js2_F01FixedFormCoreNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

The fixed-form core slot: the form-`3` layout walk, the identity plan baked from the unit's lock/lineage, and the one reader path (plan, prefill, run, scatter, bounds). Fields sit at settled offsets in layout order through the fixed frame skeleton, and an unheld layout refuses rather than being parsed from wire bytes.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
