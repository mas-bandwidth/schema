# make/kotlin.mk — the KOTLIN leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# Scaffolded by `schema new-leg kotlin`. The emitter is a packet stub:
# `make test-kotlin` is the fixture. Drop the schema_leg_kotlin build tag on
# compiler/target_kotlin.go so `schema generate --lang kotlin` joins
# the builtins.

.PHONY: test-kotlin update-goldens-kotlin
test-kotlin:
	go test ./internal/codegen/kotlin -count=1
update-goldens-kotlin: ;
# JVM corpus tests are explicit so Go-only contributors can run the emitter fixture.
.PHONY: test-kotlin-corpus build/conformance-kotlin
test-kotlin-corpus:
	experiments/spec-port-kotlin/test.sh
build/conformance-kotlin:
	experiments/spec-port-kotlin/build.sh
generated/bench/tables/kotlin/.stamp: ;

TEST_LEGS         += test-kotlin
CONFORMANCE_LEGS  += $(call unless_skipped,kotlin,build/conformance-kotlin)
BENCH_TABLES_LEGS += generated/bench/tables/kotlin/.stamp
GOLDENS_LEGS      += update-goldens-kotlin

.PHONY: kotlin-packet-oracle
kotlin-packet-oracle:
	test/kotlin-packet/gate
test-kotlin-corpus: kotlin-packet-oracle

.PHONY: kotlin-paired-packet-oracle
kotlin-paired-packet-oracle:
	test/kotlin-packet/gate mixed
