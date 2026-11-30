# make/cpp2.mk — the CPP2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# The cpp2 emitter is behind the schema_leg_cpp2 build tag, so the leg's test
# target builds with that tag.

.PHONY: test-cpp2 update-goldens-cpp2
test-cpp2:
	go test -tags schema_leg_cpp2 ./internal/codegen/cpp2 -count=1
update-goldens-cpp2: ;
build/conformance-cpp2: ;
generated/bench/tables/cpp2/.stamp: ;

TEST_LEGS         += test-cpp2
CONFORMANCE_LEGS  += $(call unless_skipped,cpp2,build/conformance-cpp2)
BENCH_TABLES_LEGS += generated/bench/tables/cpp2/.stamp
GOLDENS_LEGS      += update-goldens-cpp2
