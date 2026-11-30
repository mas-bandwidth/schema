tier: pro
PATHS: internal/codegen/java2/slot_f05-reflection-descriptors.go, internal/codegen/java2/runtime/slot_f05-reflection-descriptors.java, internal/codegen/java2/slot_f05-reflection-descriptors_test.go, compiler/carries_java2_f05-reflection-descriptors.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_F05ReflectionDescriptors(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_F05ReflectionDescriptors(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=f05-reflection-descriptors surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the fixed form exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the layout is the writer's whole type flattened, sent once per carrier and never in a record, and the reader is ONE path over one plan (docs/FIXED-FORM-ALGORITHM.md §1–§4). A count or length past its bound refuses by name before any destination byte is written, and reads refuse, never clamp. The oracle is the internal/fixedvector vectors and the pinned `*.dump` / conformance goldens, read and rewritten byte-exactly. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is f05-reflection-descriptors, charged with docs/SPEC-TABLES.md §8 (reflection/descriptors).
- descriptors (name, kind, offset, range) must agree with the generated code exactly
- unknown constructs refuse by name, never skip

## THE TASK

Fill `internal/codegen/java2/slot_f05-reflection-descriptors.go` — the emission hook, registered from its `init` via `registerSlot("f05-reflection-descriptors", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("f05-reflection-descriptors")`. Land `internal/codegen/java2/runtime/slot_f05-reflection-descriptors.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_f05-reflection-descriptors.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_F05ReflectionDescriptors` in `internal/codegen/java2/slot_f05-reflection-descriptors_test.go`): emit descriptors from a unit and require they agree field-by-field with the compiler's descriptor goldens.
- **Corpus**: tables/cards descriptor cases; compiler descriptor goldens.
- **Refusals**: descriptor offset vs the code position; unknown construct named.
- **NegativeControl** (`TestSlot_Java2_F05ReflectionDescriptorsNegativeControl`): Shift one descriptor offset in a temp copy; the comparison goes red.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_F05ReflectionDescriptors` and `TestSlot_Java2_F05ReflectionDescriptorsNegativeControl` verdicts (both green), and list the four edited files in PATHS.
