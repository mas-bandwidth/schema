tier: pro
PATHS: internal/codegen/odin/slot_p01-const-enum-flags.go, internal/codegen/odin/runtime/slot_p01-const-enum-flags.odin, internal/codegen/odin/slot_p01-const-enum-flags_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_p01-const-enum-flags_test.go: TestSlot_Odin_P01ConstEnumFlags and TestSlot_Odin_P01ConstEnumFlagsNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=p01-const-enum-flags surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files.

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (p01-const-enum-flags: const enum flags).
- Spec: docs/SPEC.md §4.3-§4.12, §5, §6 and docs/PACKET-WIRE-ALGORITHM.md — implement this slot's construct on the packet/table/fixed wire exactly as the spec states it, with every refusal the spec names.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_p01-const-enum-flags.go`: `emitConstEnumFlags(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_p01-const-enum-flags.odin`: the pre-wired `run` entry — implement the runtime surface for this construct over the foundation packet runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_p01-const-enum-flags_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): the corpus instances for this construct under examples/, examples128/, tables/, testdata/golden/ and testdata/conformance/ as the spec for this slot names them.
  - Refusal cases: truncated wire, out-of-range counts/lengths/offsets, and this construct's named refusals.
  - NegativeControl (`TestSlot_Odin_P01ConstEnumFlagsNegativeControl`): plant one concrete mutation in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
