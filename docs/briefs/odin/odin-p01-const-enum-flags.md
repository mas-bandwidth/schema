tier: pro
PATHS: internal/codegen/odin/slot_p01-const-enum-flags.go, internal/codegen/odin/runtime/slot_p01-const-enum-flags.odin, internal/codegen/odin/slot_p01-const-enum-flags_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_p01-const-enum-flags_test.go: TestSlot_Odin_P01ConstEnumFlags and TestSlot_Odin_P01ConstEnumFlagsNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=p01-const-enum-flags surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (p01-const-enum-flags: const enum flags).
- Spec: docs/SPEC.md §4.8, §4.10; PACKET-WIRE-ALGORITHM §2.2, §2.4.
- const(V,N): emit V in exactly N bits; reader refuses any value != V.
- reserved(N): emit 0; reader refuses any nonzero reserved bit.
- enum: PUT_RANGED(ordinal,0,Max) with Max = variant count (None=0, dense from 1); reader GET_RANGED so every value names a variant.
- flags: W raw bits (W = variant count or widened max); every pattern legal on read; writer asserts value < 2^W when W<64.
- Field-order items in the bit stream: no ids, no padding unless schema writes align.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_p01-const-enum-flags.go`: `emitConstEnumFlags(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_p01-const-enum-flags.odin`: the pre-wired entry point (`pub fn run` for zig, `run_p01` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_p01-const-enum-flags_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): examples/Wire.schema; testdata/wire/probe_header.bin/.bits; probearray.bin (Weapon enum); shipcreate_flags.bin.
  - Refusal cases:
  - const mismatch in probe_header
  - nonzero reserved bits
  - enum ordinal above variant count in headroom
  - NegativeControl (`TestSlot_Odin_P01ConstEnumFlagsNegativeControl`): Flip one const bit in a probe_header temp copy; the read must refuse. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
