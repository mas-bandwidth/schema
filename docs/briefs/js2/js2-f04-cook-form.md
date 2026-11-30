# js2-f04-cook-form

tier: pro
PATHS: internal/codegen/js2/slot_f04-cook-form.go, internal/codegen/js2/runtime/slot_f04-cook-form.mjs, internal/codegen/js2/slot_f04-cook-form_test.go, compiler/carries_js2_f04-cook-form.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F04CookForm(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F04CookForm(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=f04-cook-form surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_f04-cook-form.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_f04-cook-form.mjs` — the runtime module;
- `internal/codegen/js2/slot_f04-cook-form_test.go` — the Go test;
- `compiler/carries_js2_f04-cook-form.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §7 (the cooked form, the file byte for byte, the region, the write side `Cook`/`CookMeasure`); `docs/FIXED-FORM-ALGORITHM.md` §2 framings. The contract this slot owes:

- Cook framing (little-endian SCHMCOOK class) and canonical node dump; `cook/<case>.dump` is the oracle.
- Cook-write endian files reproduced byte-exactly per order.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `f04-cook-form`:

- `internal/codegen/js2/slot_f04-cook-form.go` — implement the `F04CookForm` hook `slotF04CookForm`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_f04-cook-form.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_f04-cook-form_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_f04-cook-form.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: conformance `cook/<case>.dump`, `cook-write/<name>`.

Positive round-trip: Run the cook write and assert the little-endian file is reproduced byte-exactly per order, and the canonical node dump matches `cook/<case>.dump`.

Refusals: dump differs by one node; endian swap must not match LE file.

NegativeControl: Swap two input bytes in `t.TempDir()` copy; dump must differ. `TestSlot_Js2_F04CookFormNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

The cooked form: the little-endian SCHMCOOK framing and the canonical node dump, with `cook/<case>.dump` as the oracle. Cook-write endian files are reproduced byte-exactly per order, and a single-node difference or an endian swap fails the comparison.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
