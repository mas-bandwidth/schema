# make/goose2.mk — the goose2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# The goose2 emitter is a foundation skeleton: `make test-goose2` runs the
# foundation oracle suite behind the schema_leg_goose2 build tag.

.PHONY: test-goose2 update-goldens-goose2
test-goose2:
	go test -tags schema_leg_goose2 ./internal/codegen/goose2/... -count=1
update-goldens-goose2: ;
build/conformance-goose2: ;
generated/bench/tables/goose2/.stamp: ;

TEST_LEGS         += test-goose2
CONFORMANCE_LEGS  += $(call unless_skipped,goose2,build/conformance-goose2)
BENCH_TABLES_LEGS += generated/bench/tables/goose2/.stamp
GOLDENS_LEGS      += update-goldens-goose2
