tier: pro
PATHS: internal/codegen/kotlin/kotlin.go, test/kotlin-packet/BenchMixedOracle.kt
NEEDS: kotlin-p01-const-enum-flags, kotlin-p02-int-bits, kotlin-p03-ranged-int, kotlin-p04-floats-compressed, kotlin-p05-int128-fixed, kotlin-p06-strings-bytes, kotlin-p07-packet-arrays, kotlin-p08-packet-structs-unions
TEST: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && make kotlin-paired-packet-oracle'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && make kotlin-paired-packet-oracle'

TAGS: lang=kotlin slot=bench-mixed surface=packet wave=integration

THE REPOSITORY
Work on the Kotlin stream after all eight packet slots have landed. The tagged Kotlin generator receives checked ir.Unit. Its entry point is internal/codegen/kotlin/kotlin.go. The existing make target generates Kotlin from bench/corpus/Bench.schema, compiles the emitted sources with BenchMixedOracle.kt and runs the oracle.

THE STANDARD
Follow docs/PORT-KOTLIN.md, docs/PACKET-WIRE-ALGORITHM.md §6 and docs/SPEC.md §4.3. The packet half of the paired corpus lives in bench/corpus/variants/bench_mixed.variants.bin. The C++ reference pins record zero and the logical length in testdata/wire/bench_mixed.bin and testdata/wire/bench_mixed.bits.

THE TASK
Integrate the landed packet features through the public generator. BenchMixed uses enums and flags (p01), raw integers and bit windows (p02), bounded integers (p03), raw and compressed floats (p04), int128 and fixed point (p05), strings and bytes (p06), arrays (p07), and nested declarations and unions (p08). Reuse their emitted operations. Keep the complete Bench.schema compilation as the exercise. Preserve the foundation's existing generated codecs.

For every one of the 64 records, decode using the generated reader, verify its logical bit count, finish the packet and encode the decoded value into a fresh writer. Compare the writer’s bit count and every wire byte with that record. Compare record zero to its separate pin. For a refusal control flip one bit of the leading 16-bit const in a private copy of a valid record and require the generated reader to refuse it. Read the original again to prove the accepting twin. Keep the shared fixture bytes and the make target intact.

PUBLIC TEXT
Describe the generated wire behavior and cite the fixture paths.

REPORT
Give the tested commit, command exit status, number of records checked, logical bits and bytes per record, and the observed result for the changed const.
