# Kotlin port foundation

Build on JDK 21 with `kotlinc` on PATH. `JAVA_HOME` and `KOTLINC` may select the installed JDK and compiler. No Gradle or Maven download is needed. From this directory run:

    ./build.sh
    ./test.sh
    ./test.sh feature_id

The build discovers production files in `src/*.kt` and `features/*/src/*.kt`. Tests run from the repository root. The foundation suite reads C++'s ProbeBits byte and bit-count pins and both the accepted and refused packet-end cases directly from `testdata/wire`. It also checks alignment, bounded writes, canonical unsigned LEB128 and terminal read refusal. The full runner builds all feature sources and invokes every test entry point. A focused run builds the foundation and only that feature, so another card cannot supply an accidental dependency.

## Adding one independent feature

Own `features/<id>/src/*.kt` and `features/<id>/test/*.kt`. Use a unique package such as `schema.kotlin.features.<id>`. Every test file has a package declaration and a top-level `fun main()`. Use `check` for assertions. Run the focused command above and compare against the named shared fixture directly. Keep generated outputs in the ignored build directory.

The foundation package `schema.kotlin` supplies `BitReader` and `BitWriter`. The width argument for `bits` is 1 through 64 inclusive. For a constant zero-width range, emit and consume nothing. `position` reports logical bits before final padding. An invalid read raises `WireRefusal` and poisons the reader. Writers have a fixed byte capacity and return false on refusal; `packet()` then returns null. `bytes` handles byte alignment. `varUInt` implements canonical unsigned 64-bit LEB128. Supply signed, ranged and schema-specific rules in the owning feature.

For a table driver surface, implement `schema.kotlin.Surface` with a public no-argument class. List its fully qualified class name in the feature's own `surface` file, one per line. The build assembles the JVM service registry. From the repository root invoke `experiments/spec-port-kotlin/driver <derived-manifest> list` or `driver <derived-manifest> <surface> <outdir>` according to `test/conformance/README.md`. Only implemented surfaces are advertised. At foundation stage the table surface list is empty. Packet feature tests can use their shared pins independently of table surface support.

## Compiler target

Build the Schema CLI with `go build -tags schema_leg_kotlin -o build/schema-kotlin ./cmd/schema`, then use its `generate --lang kotlin` command. The tagged emitter ships the same wire runtime used by the foundation tests. Its initial declaration surface emits enums in declaration order with None at ordinal zero. Other packet declarations receive an unsupported-declaration error until their emitter lands. The normal Make targets are `make test-kotlin` for the Go generator fixture and `make test-kotlin-corpus` for the JVM suite.
