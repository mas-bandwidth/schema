tier: pro
PATHS: internal/codegen/java2/slot_f01-fixed-form-core.go, internal/codegen/java2/runtime/slot_f01-fixed-form-core.java, internal/codegen/java2/slot_f01-fixed-form-core_test.go, compiler/carries_java2_f01-fixed-form-core.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=f01-fixed-form-core surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the fixed form exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the layout is the writer's whole type flattened, sent once per carrier and never in a record, and the reader is ONE path over one plan (docs/FIXED-FORM-ALGORITHM.md §1–§4). A count or length past its bound refuses by name before any destination byte is written, and reads refuse, never clamp. The oracle is the internal/fixedvector vectors and the pinned `*.dump` / conformance goldens, read and rewritten byte-exactly. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is f01-fixed-form-core, charged with docs/FIXED-FORM-ALGORITHM.md §1–§4 (the form-3 core) and the internal/fixedvector reference.
- a fixed layout places fields at settled offsets in layout order through the fixed frame skeleton
- layout identity comes from the unit's lock/lineage, never from wire bytes; an unheld layout refuses
- this slot is the base the other fixed slots build on

## THE TASK

Fill `internal/codegen/java2/slot_f01-fixed-form-core.go` — the emission hook, registered from its `init` via `registerSlot("f01-fixed-form-core", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("f01-fixed-form-core")`. Land `internal/codegen/java2/runtime/slot_f01-fixed-form-core.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_f01-fixed-form-core.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_F01FixedFormCore` in `internal/codegen/java2/slot_f01-fixed-form-core_test.go`): read a fixed vector, then write the record back and require the pinned bytes to match.
- **Corpus**: internal/fixedvector vectors; tables/block fixed instances.
- **Refusals**: layout identity not in the lock; frame truncated one byte.
- **NegativeControl** (`TestSlot_Java2_F01FixedFormCoreNegativeControl`): Truncate a fixed frame in a temp copy; the read is refused and the frame is never zero-filled.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_F01FixedFormCore` and `TestSlot_Java2_F01FixedFormCoreNegativeControl` verdicts (both green), and list the four edited files in PATHS.
