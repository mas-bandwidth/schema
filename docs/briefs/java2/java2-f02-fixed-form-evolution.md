tier: pro
PATHS: internal/codegen/java2/slot_f02-fixed-form-evolution.go, internal/codegen/java2/runtime/slot_f02-fixed-form-evolution.java, internal/codegen/java2/slot_f02-fixed-form-evolution_test.go, compiler/carries_java2_f02-fixed-form-evolution.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=f02-fixed-form-evolution surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the fixed form exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the layout is the writer's whole type flattened, sent once per carrier and never in a record, and the reader is ONE path over one plan (docs/FIXED-FORM-ALGORITHM.md §1–§4). A count or length past its bound refuses by name before any destination byte is written, and reads refuse, never clamp. The oracle is the internal/fixedvector vectors and the pinned `*.dump` / conformance goldens, read and rewritten byte-exactly. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is f02-fixed-form-evolution, charged with docs/FIXED-FORM-ALGORITHM.md §5 (evolution).
- a reader reads layouts recorded in the lineage lock, including retired ones, under writer-range rules
- an invented layout refuses

## THE TASK

Fill `internal/codegen/java2/slot_f02-fixed-form-evolution.go` — the emission hook, registered from its `init` via `registerSlot("f02-fixed-form-evolution", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("f02-fixed-form-evolution")`. Land `internal/codegen/java2/runtime/slot_f02-fixed-form-evolution.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_f02-fixed-form-evolution.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_F02FixedFormEvolution` in `internal/codegen/java2/slot_f02-fixed-form-evolution_test.go`): read each evolution vector under its recorded layout and write it back byte-exactly.
- **Corpus**: internal/fixedvector evolution vectors; retired-layout cases.
- **Refusals**: layout absent from the lock; retired layout past the writer range.
- **NegativeControl** (`TestSlot_Java2_F02FixedFormEvolutionNegativeControl`): Present an unrecorded layout id in a temp copy; the read refuses.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_F02FixedFormEvolution` and `TestSlot_Java2_F02FixedFormEvolutionNegativeControl` verdicts (both green), and list the four edited files in PATHS.
