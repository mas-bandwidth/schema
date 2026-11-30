# js2-f05-reflection-descriptors

tier: pro
PATHS: internal/codegen/js2/slot_f05-reflection-descriptors.go, internal/codegen/js2/runtime/slot_f05-reflection-descriptors.mjs, internal/codegen/js2/slot_f05-reflection-descriptors_test.go, compiler/carries_js2_f05-reflection-descriptors.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F05ReflectionDescriptors(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F05ReflectionDescriptors(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=f05-reflection-descriptors surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_f05-reflection-descriptors.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_f05-reflection-descriptors.mjs` — the runtime module;
- `internal/codegen/js2/slot_f05-reflection-descriptors_test.go` — the Go test;
- `compiler/carries_js2_f05-reflection-descriptors.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §8 (reflection: the descriptors, the type view, the unit registry). The contract this slot owes:

- Descriptors (name, kind, offset, range) must agree with generated code exactly.
- Unknown constructs refuse by name, never skip.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `f05-reflection-descriptors`:

- `internal/codegen/js2/slot_f05-reflection-descriptors.go` — implement the `F05ReflectionDescriptors` hook `slotF05ReflectionDescriptors`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_f05-reflection-descriptors.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_f05-reflection-descriptors_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_f05-reflection-descriptors.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/cards` descriptor cases; compiler descriptor goldens.

Positive round-trip: Walk the unit and assert each descriptor (name, kind, offset, range) agrees with the generated code exactly, against the compiler descriptor goldens.

Refusals: descriptor offset vs code position; unknown construct named.

NegativeControl: Shift one descriptor offset in `t.TempDir()` copy; comparison goes red. `TestSlot_Js2_F05ReflectionDescriptorsNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Reflection descriptors: the (name, kind, offset, range) view of a unit must agree with the generated code exactly. An unknown construct is refused by name, never skipped, and a shifted descriptor offset fails the comparison.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
