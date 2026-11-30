# make/scala.mk — the SCALA leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# Scaffolded by `schema new-leg scala`. The emitter is a packet stub:
# `make test-scala` is the fixture. Drop the schema_leg_scala build tag on
# compiler/target_scala.go so `schema generate --lang scala` joins
# the builtins.

.PHONY: test-scala update-goldens-scala
test-scala:
	go test ./internal/codegen/scala -count=1
update-goldens-scala: ;
# JVM corpus tests are explicit so Go-only contributors can run the emitter fixture.
.PHONY: test-scala-corpus build/conformance-scala
test-scala-corpus:
	experiments/spec-port-scala/test.sh
build/conformance-scala:
	experiments/spec-port-scala/build.sh
generated/bench/tables/scala/.stamp: ;

TEST_LEGS         += test-scala
CONFORMANCE_LEGS  += $(call unless_skipped,scala,build/conformance-scala)
BENCH_TABLES_LEGS += generated/bench/tables/scala/.stamp
GOLDENS_LEGS      += update-goldens-scala
