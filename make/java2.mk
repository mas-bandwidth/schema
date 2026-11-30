# make/java2.mk — the JAVA2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# The java2 target is behind the schema_leg_java2 build tag until the packet
# surface has claims in compiler/*_test.go; `make test-java2` is the fixture.

.PHONY: test-java2 update-goldens-java2
test-java2:
	go test -tags schema_leg_java2 -count=1 ./internal/codegen/java2
update-goldens-java2: ;
build/conformance-java2: ;
generated/bench/tables/java2/.stamp: ;

TEST_LEGS         += test-java2
CONFORMANCE_LEGS  += $(call unless_skipped,java2,build/conformance-java2)
BENCH_TABLES_LEGS += generated/bench/tables/java2/.stamp
GOLDENS_LEGS      += update-goldens-java2
