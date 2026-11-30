# AGENTS.md — generated map of test/

Do not edit. `make map` regenerates this file. Root: [AGENTS.md](../AGENTS.md). Rules: [CONTRIBUTING.md](../docs/CONTRIBUTING.md).

| dir | purpose | guard | command |
| --- | --- | --- | --- |
| `bench/` | C++ bench drivers | `make test` | `./build/schema_test_bench` |
| `c/` | C packet tests | `make test-c` | `make test-c` |
| `c-hostile/` | C hostile-corpus runner | `make schema-c-runs-hostile-corpus` | `make schema-c-runs-hostile-corpus` |
| `c-ludicrous/` | C int128 tests | `make test-c` | `make test-c` |
| `c-tables/` | C table tests | `make test-c` | `make test-c` |
| `c-two-units/` | C two units in one TU | `make tables-c-two-units` | `make tables-c-two-units` |
| `conformance/` | cross-language table matrix | `make conformance` | `make conformance` |
| `cookgen/` | cook fixture generator | `make tables-cook-scale` | `go build -o build/cookgen ./test/cookgen` |
| `cpp-hostile/` | C++ hostile-corpus runner | `make schema-cpp-runs-hostile-corpus` | `make schema-cpp-runs-hostile-corpus` |
| `cpp-tables/` | C++ table runtime-home digest | `make tables-cpp-runtime-home` | `make tables-cpp-runtime-home` |
| `cs/` | C# packet tests | `make test-cs` | `make test-cs` |
| `cs-block/` | C# block tests | `make test-cs` | `make test-cs` |
| `cs-cook/` | C# cook tests | `make test-cs` | `make test-cs` |
| `cs-hostile/` | C# hostile-corpus runner | `make schema-cs-runs-hostile-corpus` | `make schema-cs-runs-hostile-corpus` |
| `cs-ludicrous/` | C# int128 tests | `make test-cs` | `make test-cs` |
| `cs-tables/` | C# table tests | `make test-cs` | `make test-cs` |
| `cs-view/` | C# view tests | `make test-cs` | `make test-cs` |
| `dart/` | Dart packet tests | `make test-dart` | `make test-dart` |
| `dart-hostile/` | Dart hostile-corpus runner | `make schema-dart-runs-hostile-corpus` | `make schema-dart-runs-hostile-corpus` |
| `dart-ludicrous/` | Dart int128 tests | `make test-dart` | `make test-dart` |
| `dart-tables/` | Dart table tests | `make test-dart` | `make test-dart` |
| `elixir/` | Elixir packet tests | `make test-elixir` | `make test-elixir` |
| `elixir-alloc/` | Elixir allocation tests | `make test-elixir` | `make test-elixir` |
| `elixir-filemodule/` | Elixir file-module tests | `make test-elixir` | `make test-elixir` |
| `elixir-fixedform/` | Elixir fixed-form tests | `make test-elixir` | `make test-elixir` |
| `elixir-hostile/` | Elixir hostile-corpus runner | `make schema-elixir-runs-hostile-corpus` | `make schema-elixir-runs-hostile-corpus` |
| `elixir-ludicrous/` | Elixir int128 tests | `make test-elixir` | `make test-elixir` |
| `elixir-soak/` | Elixir tables soak, allocation count | `make tables-elixir-soak` | `make tables-elixir-soak` |
| `elixir-tables/` | Elixir table tests | `make test-elixir` | `make test-elixir` |
| `elixir-view/` | Elixir view tests | `make test-elixir` | `make test-elixir` |
| `elixir-warning-control/` | Elixir warning-control tests | `make test-elixir` | `make test-elixir` |
| `fixed-empty-batch/` | fixed-form empty-batch and record-size fixtures | `go test -run TestSpecFixedFormEdges ./compiler/` | `go test -run TestSpecFixedFormEdges ./compiler/` |
| `fsharp/` | F# conformance harness | `go test ./internal/codegen/fsharp` | `go test ./internal/codegen/fsharp -skip '^TestSlot_'` |
| `generated-tree/` | committed generated/ verify | `test/generated-tree/verify` | `make generated-current` |
| `go/` | Go packet tests | `make test-go` | `make test-go` |
| `go-hostile/` | generated Go hostile-corpus runner | `make schema-go-runs-hostile-corpus` | `make schema-go-runs-hostile-corpus` |
| `go-ludicrous/` | Go int128 tests | `make test-go` | `make test-go` |
| `go-tables/` | Go table tests | `make test-go` | `make test-go` |
| `goldens/` | all-or-nothing wrapper for make update-goldens | `make update-goldens` | `make update-goldens` |
| `goose/` | Goose packet tests | `make test-goose` | `make test-goose` |
| `goose-hostile/` | Goose hostile-corpus runner | `make schema-goose-runs-hostile-corpus` | `make schema-goose-runs-hostile-corpus` |
| `goose-ludicrous/` | Goose int128 tests | `make test-goose` | `make test-goose` |
| `guard/` | C++ include-guard test | `./build/schema_test_guard` | `./build/schema_test_guard` |
| `happy/` | per-PR happy path: one round trip per language (make/happy-path.mk) | `make happy-c` | `make happy-<lang>` |
| `java/` | Java packet tests | `make test-java` | `make test-java` |
| `java-fixedform/` | Java fixed-form tests | `make test-java` | `make test-java` |
| `java-hostile/` | Java hostile-corpus runner | `make schema-java-runs-hostile-corpus` | `make schema-java-runs-hostile-corpus` |
| `java-ludicrous/` | Java int128 tests | `make test-java` | `make test-java` |
| `java-tables/` | Java table tests | `make test-java` | `make test-java` |
| `java-view/` | Java unit-view listing | `make tables-java-view` | `make tables-java-view` |
| `js/` | JS packet tests | `make test-js` | `make test-js` |
| `js-hostile/` | JS hostile-corpus runner | `make schema-js-runs-hostile-corpus` | `make schema-js-runs-hostile-corpus` |
| `js-ludicrous/` | JS int128 tests | `make test-js` | `make test-js` |
| `js-tables/` | JS table tests | `make test-js` | `make test-js` |
| `js-view/` | JS view listing program | `make tables-js-view` | `make tables-js-view` |
| `lobster-runtime-home/` | Lobster runtime-home check | `make tables-lobster-runtime-home` | `make tables-lobster-runtime-home` |
| `lua/` | Lua interpreter harness | `make test-lua` | `make test-lua` |
| `luau-ludicrous/` | Luau int128 tests | `make test-luau` | `make test-luau` |
| `luau-runtime-home/` | Luau runtime-home check | `make tables-luau-runtime-home` | `make tables-luau-runtime-home` |
| `message-one-encoding/` | message form one-encoding fixture | `make test-go` | `go test -run TestSpecMessageFormHasOneEncoding ./compiler/` |
| `moo-runtime-home/` | moo runtime-home check | `make tables-moo-runtime-home` | `make tables-moo-runtime-home` |
| `non-canonical/` | non-canonical spelling wire vectors | `go test -run TestCorpusNonCanonicalSpellings ./compiler/` | `go test -run TestCorpusNonCanonicalSpellings ./compiler/` |
| `packet-cfloat-endpoints/` | accepted compressed-float packet endpoints | `make packet-cfloat-endpoints-go, make packet-cfloat-endpoints-js` | `make packet-cfloat-endpoints-go packet-cfloat-endpoints-js` |
| `packet-defaults/` | packet default-value gates | `make test` | `make test` |
| `packet-end/` | packet end-check fixture | `make test-go` | `go test -run TestSpecPacketEndIsChecked ./compiler/` |
| `packet-finite/` | packet finite-float gates | `make test-go, make test-dart, make test-elixir, make test-lua, make test-luau` | `make packet-finite-go packet-finite-dart packet-finite-elixir packet-finite-lua packet-finite-luau` |
| `packet-text/` | packet UTF-8 gates | `make test` | `make test` |
| `packet-void/` | packet void-arm drivers, one per leg, over testdata/wire/packet-void/cases.txt | `make packet-void-<leg>` | `make packet-void-pins` |
| `packet-write-bareint/` | packet Write bare-integer width fixture | `go test -run TestSpecPacketWriteBareIntWidth ./compiler/` | `go test -run TestSpecPacketWriteBareIntWidth ./compiler/` |
| `packet-write-cfloat/` | packet Write compressed-float range fixture | `make test-go` | `go test -run TestSpecPacketWriteRefusesOffRangeCompressedFloat ./compiler/` |
| `packet-write-refusal/` | packet Write refusal fixtures for the assert legs | `make test-c, make test-cpp, make test-cs, make test-unity, make test-rust, make test-java, make test-dart` | `make packet-write-refusal-rust` |
| `packet-write-text/` | packet text write contract fixtures | `go test -run TestSpecPacketWriteChecksText ./compiler/` | `go test -run TestSpecPacketWriteChecksText ./compiler/` |
| `pointer-target-type/` | pointer target-type fixtures | `go test -run TestSpecPointerTargetTypeChecked ./compiler/` | `go test -run TestSpecPointerTargetTypeChecked ./compiler/` |
| `proof/` | 3.0.0 proof snapshot (internal gate) | `make proof` | `make proof-write` |
| `registry/` | the test registry: every test, language, tier, type and stored query | `go run ./tools/schema-test run --group pr` | `go run ./tools/schema-test coverage` |
| `rust/` | Rust packet tests | `make test-rust` | `make test-rust` |
| `rust-agree/` | Rust accessor/descriptor agreement gate | `make tables-rust-accessor-descriptor-agreement` | `make tables-rust-accessor-descriptor-agreement` |
| `rust-alloc/` | Rust allocation gate, per read path | `make tables-rust-alloc` | `make tables-rust-alloc` |
| `rust-cookmap/` | Rust cook of every map and list instance | `make tables-rust-cook-map` | `make tables-rust-cook-map` |
| `rust-fixedform/` | Rust fixed-form tests | `make test-rust` | `make test-rust` |
| `rust-fuzz/` | Rust fuzz driver | `make test-rust` | `make test-rust` |
| `rust-hostile/` | Rust hostile-corpus runner | `make schema-rust-runs-hostile-corpus` | `make schema-rust-runs-hostile-corpus` |
| `rust-ludicrous/` | Rust int128 tests | `make test-rust` | `make test-rust` |
| `rust-soak/` | Rust tables soak, allocator call count | `make tables-rust-soak` | `make tables-rust-soak` |
| `rust-view/` | Rust unit-view listing driver | `make tables-rust-view` | `make tables-rust-view` |
| `skipped-value/` | skipped-value validation fixtures | `go test -run TestSpecSkippedValueIsValidated ./compiler/` | `go test -run TestSpecSkippedValueIsValidated ./compiler/` |
| `slowgate/` | SCHEMA_SLOW proof wrapper | `make slow-gate-scan` | `make slow-gate-scan` |
| `table-base64/` | table base64 gates | `make test` | `make test` |
| `tables/` | C++ table tests | `make test` | `./build/schema_test_tables` |
| `testguard/` | tools/testguard configs, baselines and coverage tables for the ci-policy rows | `go test ./tools/testguard` | `go run ./tools/testguard check --config test/testguard/ci-policy-rest.tsv RECORD...` |
| `unity/` | Unity C# packet wire tests | `make test-unity` | `make unity-wire` |
| `unity-hostile/` | Unity C# hostile-corpus runner | `make schema-unity-runs-hostile-corpus` | `make schema-unity-runs-hostile-corpus` |
| `verify-bitphase/` | 18-language packet 0..63 bit-phase sweep | `make verify-bitphase-js` | `./build/verify-bitphase-bin --lang all` |
| `verify-canonical/` | 18-language canonical-write permutation gate | `make verify-canonical-js` | `./build/verify-canonical-bin --lang all` |
| `verify-reuse/` | 18-language dirty-instance and sub-slice reuse gate | `make verify-reuse-js` | `./build/verify-reuse-bin --lang all` |
| `verify-tablegen/` | 18-language random 2-generation schema & lineage fuzzer | `make verify-tablegen-js` | `./build/verify-tablegen-bin --lang all` |
| `verify-vm/` | VM optimization fast-verify deep runner | `make verify-js-bench` | `go build -o build/vmverify ./test/verify-vm` |
| `vocabgen/` | wide-vocabulary generator | `make check` | `go run ./test/vocabgen` |
