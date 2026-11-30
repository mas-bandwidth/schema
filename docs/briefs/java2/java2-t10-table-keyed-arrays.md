tier: pro
PATHS: internal/codegen/java2/slot_t10-table-keyed-arrays.go, internal/codegen/java2/runtime/slot_t10-table-keyed-arrays.java, internal/codegen/java2/slot_t10-table-keyed-arrays_test.go, compiler/carries_java2_t10-table-keyed-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t10-table-keyed-arrays surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t10-table-keyed-arrays, charged with docs/SPEC-TABLES.md §3.2 (enum-keyed arrays).
- kind 16; N is the number of slots present; each present slot is a triple: key reference (the variant's fnv1a64 name hash), L, then L bytes of element
- placed by that key; wire order is not compared to the reader's enum ordinal; an unknown key is skipped by its L; a slot the writer did not send keeps its default
- a repeated key refuses the load (wire_damaged); a key reference of 0 refuses the load (wire_damaged); kind 14 read as kind 16, or the reverse, is kind_mismatch

## THE TASK

Fill `internal/codegen/java2/slot_t10-table-keyed-arrays.go` — the emission hook, registered from its `init` via `registerSlot("t10-table-keyed-arrays", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t10-table-keyed-arrays")`. Land `internal/codegen/java2/runtime/slot_t10-table-keyed-arrays.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t10-table-keyed-arrays.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T10TableKeyedArrays` in `internal/codegen/java2/slot_t10-table-keyed-arrays_test.go`): save each keyed-array instance to the wire and load it back; the resaved bytes equal the pinned wire.
- **Corpus**: tables/maps, tables/stream.
- **Refusals**: key reference 0; repeated key; kind 14 where kind 16 is declared.
- **NegativeControl** (`TestSlot_Java2_T10TableKeyedArraysNegativeControl`): Duplicate a key in a temp copy where it is refused; the read refuses.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T10TableKeyedArrays` and `TestSlot_Java2_T10TableKeyedArraysNegativeControl` verdicts (both green), and list the four edited files in PATHS.
