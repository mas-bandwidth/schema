# js2-p01-const-enum-flags

tier: pro
PATHS: internal/codegen/js2/slot_p01-const-enum-flags.go, internal/codegen/js2/runtime/slot_p01-const-enum-flags.mjs, internal/codegen/js2/slot_p01-const-enum-flags_test.go, compiler/carries_js2_p01-const-enum-flags.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=p01-const-enum-flags surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_p01-const-enum-flags.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_p01-const-enum-flags.mjs` — the runtime module;
- `internal/codegen/js2/slot_p01-const-enum-flags_test.go` — the Go test;
- `compiler/carries_js2_p01-const-enum-flags.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC.md` §4.8 (unions), §4.10 (declined constructs); `docs/PACKET-WIRE-ALGORITHM.md` §2.2 (WRITE_ITEM), §2.4 (WRITE_SCALAR), §6 (the oracle fixtures). The contract this slot owes:

- `const(V,N)`: emit `V` in exactly `N` bits; reader refuses any value `!= V`.
- `reserved(N)`: emit `0`; reader refuses any nonzero reserved bit.
- `enum`: `PUT_RANGED(ordinal,0,Max)` with `Max` = variant count (None=0, dense from 1); reader `GET_RANGED` so every value names a variant.
- `flags`: `W` raw bits (`W` = variant count or widened max); every pattern legal on read; writer asserts value `< 2^W` when `W<64`.
- Field-order items in the bit stream: no ids, no padding unless schema writes align.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `p01-const-enum-flags`:

- `internal/codegen/js2/slot_p01-const-enum-flags.go` — implement the `P01ConstEnumFlags` hook `slotP01ConstEnumFlags`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_p01-const-enum-flags.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_p01-const-enum-flags_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_p01-const-enum-flags.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `examples/Wire.schema`; `testdata/wire/probe_header.bin/.bits`; `probearray.bin` (Weapon enum); `shipcreate_flags.bin`.

Positive round-trip: Emit `examples/Wire.schema`, write and read `probe_header` (const/reserved), the `Weapon` enum in `probearray`, and the `shipcreate` flags; assert byte-for-byte against the pinned `.bits`.

Refusals: const mismatch in probe_header; nonzero reserved bits; enum ordinal above variant count in headroom.

NegativeControl: Flip one const bit in a `probe_header` `t.TempDir()` copy; the read must refuse. `TestSlot_Js2_P01ConstEnumFlagsNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Const/enum/flags on the packet wire: `const(V,N)` writes `V` in exactly `N` bits and the reader refuses any other value; `reserved(N)` writes zero and refuses nonzero; `enum` is `PUT_RANGED` over the dense variant count; `flags` is `W` raw bits. The bit stream carries no ids and no padding.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
