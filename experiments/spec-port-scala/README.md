# Scala port foundation

Use Scala CLI on JDK 21. Set `JAVA_HOME` to the JDK and put `scala-cli` on PATH, or set `SCALA_CLI` to the executable. The build pins Scala 3.10.1. From this directory run:

    ./build.sh
    ./test.sh
    ./test.sh feature_id

The full suite compiles and runs every feature. The focused command compiles only the foundation and the named feature, runs the foundation checks, then runs that feature's tests. Tests run from the repository root so they can open shared corpus paths directly. The foundation checks the C++ ProbeBits bytes, logical bit count, and decoded field values, and accepts or refuses the shared packet-end cases. It also covers alignment, LEB128 and sticky refusal. The driver jar stays in the ignored build directory.

## Adding a feature

Own `features/<id>/src/*.scala` and `features/<id>/test/CodecTest.scala`. Use package `schema.scalaport.features.<id>` and define `object CodecTest` with a `main(args: Array[String]): Unit` entry point. Import `schema.scalaport.*` for wire primitives. Tests read the named shared fixtures and fail with a nonzero exit on disagreement.

`BitReader.bits(width)` and `BitWriter.bits(value, width)` support widths 1–64. A Scala Long carries the raw bit pattern of an unsigned value, including bit 63. Degenerate ranges omit the field. The reader raises `WireRefusal` on malformed data and rejects further reads. The bounded writer returns false on refusal and subsequently returns None from `packet()`. Read `position` before `finish()` to obtain the logical bit count. `bytes` aligns to the next byte, and `varUInt` implements canonical unsigned 64-bit LEB128.

A table surface may supply a public no-argument class implementing `Surface`. Put its fully qualified class name into the feature's own `surface` file. The build assembles service registrations for Java's ServiceLoader. The driver takes `<derived-manifest> list` or `<derived-manifest> <surface> <outdir>` from the repository root, as specified in `test/conformance/README.md`. Only implemented surfaces are listed; the foundation starts with an empty table surface list.

## Compiler target

Build the Schema CLI with `go build -tags schema_leg_scala -o build/schema-scala ./cmd/schema`, then use its `generate --lang scala` command. The tagged emitter ships the same wire runtime used by the foundation tests. Its initial declaration surface emits enums in declaration order with None at ordinal zero. Other packet declarations receive an unsupported-declaration error until their emitter lands. The normal Make targets are `make test-scala` for the Go generator fixture and `make test-scala-corpus` for the JVM suite.
