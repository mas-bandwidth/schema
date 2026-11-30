tier: pro
PATHS: internal/codegen/zig/slot_p02-int-bits.go, internal/codegen/zig/runtime/slot_p02-int-bits.zig, internal/codegen/zig/slot_p02-int-bits_test.go
NEEDS: none
TEST: internal/codegen/zig/slot_p02-int-bits_test.go: TestSlot_Zig_P02IntBits and TestSlot_Zig_P02IntBitsNegativeControl fail at base and pass at head under zig's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_zig -v -count=1 -run "^TestSlot_Zig_P02IntBits(|NegativeControl)$" ./internal/codegen/zig/'

TAGS: lang=zig slot=p02-int-bits surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/zig. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (p02-int-bits: int bits).
- Spec: docs/SPEC.md §4.3, §4.6; PACKET-WIRE-ALGORITHM §1.1, §1.4, §2.4.
- bits(N): PUT_VALUE(value,N), N in [1,64]; wider than 32 splits low-32 first.
- bare intN/uintN: exactly N raw bits; signed casts to same-width unsigned first (sign-extension corrupts).
- bool: one bit. Exhaustion mid-field refuses (bits_read+n <= 8*num_bytes checked first).
- PUT_BITS/GET_BITS width is [1,32]; degenerate widths emit no call.
- Hooks to fill in:
  1. `internal/codegen/zig/slot_p02-int-bits.go`: `emitIntBits(u *ir.Unit) error` — emit this construct for the generated Zig surface.
  2. `internal/codegen/zig/runtime/slot_p02-int-bits.zig`: the pre-wired entry point (`pub fn run` for zig, `run_p02` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/zig/runtime.
- Shared corpus vectors to execute via `zigrun` (zig test) in `slot_p02-int-bits_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): examples/Wire.schema (bits 9/33/64); testdata/wire/probebits.bin/.bits; bench_bits.bin/.bits.
  - Refusal cases:
  - truncated final byte
  - write value not fitting declared width
  - NegativeControl (`TestSlot_Zig_P02IntBitsNegativeControl`): Truncate probebits by one byte in temp copy; reads past the end must refuse. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
