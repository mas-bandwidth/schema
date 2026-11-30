# The Odin port: foundation

Odin (official release, game-dev native) is a packet-wire target in the
sense of docs/PACKET-WIRE-ALGORITHM.md: a packet carries no form byte, no
framing, no terminator and no trailer; knowledge is in the generated code
on both ends. This page records the port's state and the design the
feature cards copy. It is a draft: it fills in as the cards land, the way
PORT-LUAU.md records a finished port.

**The pin.** Odin dev-2026-11-nightly (`~/sdk/bin/odin` on the MacBook,
`odin version` reports `dev-2026-11-nightly:9a69916`). A toolchain gate
that refuses an unresolved pin, in the shape of the other legs' gates,
is owed.

## What is in the tree

`test/conformance/odin/` (branch `aurora/odin-foundation`):

- `packet.odin` — the packet codec runtime: LSB-first bit streams
  (`put_bits`/`get_bits`, `put_value`/`get_value`, 32-bit groups),
  ranged integers with degenerate zero-bit ranges, `align`, the
  align-forcing bytes/string primitives with interior-null and UTF-8
  refusal, finite-only `float32`/`float64`, compressed float with the
  two-rounding rule, and the END rule. Reads refuse in every build;
  writes assume trusted data (SPEC §5).
- `packet_test.odin` — `odin test .`: bit packing across a qword,
  ranged/degenerate/align/string, floats and compressed-float endpoints.
  Green on the pinned toolchain.
- `main.odin` — the conformance driver skeleton: it checks a golden
  `.bin`/`.bits` pair (CEIL8 size, END padding), e.g. `probebits.bin`
  at 202 bits. Feature cards extend it to decode and re-encode each
  type and require byte-identical output (oracle §6).
- `ci.json` — the runner line and foundation scope.

## What is not yet done

- The generator target in `compiler/` (the Odin emitter), in the shape
  PORT-LUAU.md and PORT-MOO.md lay out.
- The techniques register column in docs/PORTING.md.
- The negative controls (one per named refusal, PACKET-WIRE-ALGORITHM §6.7)
  and the gate that fails on the bare foundation and passes with the
  first feature, per the port brief.
- The fixed-form (form 3) surface from docs/FIXED-FORM-ALGORITHM.md and
  the table wire. Nothing from the table wire belongs in this codec.
