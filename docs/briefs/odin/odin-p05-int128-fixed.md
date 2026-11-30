tier: pro
PATHS: internal/codegen/odin/slot_p05-int128-fixed.go, internal/codegen/odin/runtime/slot_p05-int128-fixed.odin, internal/codegen/odin/slot_p05-int128-fixed_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_p05-int128-fixed_test.go: TestSlot_Odin_P05Int128Fixed and TestSlot_Odin_P05Int128FixedNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=p05-int128-fixed surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (p05-int128-fixed: int128 fixed).
- Spec: docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.4, §3.3 int128/fixed.
- uint128 bare: two 64-bit values, low first. Bare int128 / ranged uint128 do not compile.
- int128 ranged via PUT_RANGED over 128 bits; bytes equal int64 where the range fits 64 bits.
- fixed(I,F): offset = raw-(min<<F) in bitlen(max-min)+F bits, groups from the bottom; min==max costs ZERO bits.
- Reader refuses offset above raw span; raw=(min<<F)+offset; exact round trip, never clamped.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_p05-int128-fixed.go`: `emitInt128Fixed(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_p05-int128-fixed.odin`: the pre-wired entry point (`pub fn run` for zig, `run_p05` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_p05-int128-fixed_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): examples128/Ludicrous.schema; testdata/wire/ludicrous_state.bin/.bits; §6.4 fixed.txt/int128.txt/uint128.txt.
  - Refusal cases:
  - fixed offset above raw span
  - truncation mid 128-bit group
  - NegativeControl (`TestSlot_Odin_P05Int128FixedNegativeControl`): Raise a fixed offset one above span in temp copy; refused. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
