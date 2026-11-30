tier: pro
PATHS: internal/codegen/java2/slot_t15-table-packet-types.go, internal/codegen/java2/runtime/slot_t15-table-packet-types.java, internal/codegen/java2/slot_t15-table-packet-types_test.go, compiler/carries_java2_t15-table-packet-types.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T15TablePacketTypes(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T15TablePacketTypes(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t15-table-packet-types surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t15-table-packet-types, charged with docs/SPEC-TABLES.md §3 (packet-typed fields); docs/PACKET-WIRE-ALGORITHM.md inside.
- the embedded packet value is bit-packed LSB-first with packet refusals unchanged
- following table fields resume at the table position after the packet value, never a guessed boundary

## THE TASK

Fill `internal/codegen/java2/slot_t15-table-packet-types.go` — the emission hook, registered from its `init` via `registerSlot("t15-table-packet-types", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t15-table-packet-types")`. Land `internal/codegen/java2/runtime/slot_t15-table-packet-types.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t15-table-packet-types.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T15TablePacketTypes` in `internal/codegen/java2/slot_t15-table-packet-types_test.go`): save each packet-typed instance to the wire and load it back; the resaved bytes equal the pinned wire.
- **Corpus**: tables/messages; testdata/wire goldens of the embedded type.
- **Refusals**: NaN inside the embedded packet; packet truncated mid-value.
- **NegativeControl** (`TestSlot_Java2_T15TablePacketTypesNegativeControl`): Flip a float to NaN inside the embedded packet copy; the table read refuses.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T15TablePacketTypes` and `TestSlot_Java2_T15TablePacketTypesNegativeControl` verdicts (both green), and list the four edited files in PATHS.
