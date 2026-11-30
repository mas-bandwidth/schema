# make/rust2.mk — the RUST2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# The emitter is a clean-room foundation: the packet bit stream and the form-1
# / form-3 table frame core live in internal/codegen/rust2, and
# `make test-rust2` runs the foundation oracle with the schema_leg_rust2 tag.

.PHONY: test-rust2 update-goldens-rust2
test-rust2:
	go test -tags schema_leg_rust2 ./internal/codegen/rust2 -count=1
update-goldens-rust2: ;
build/conformance-rust2: ;
generated/bench/tables/rust2/.stamp: ;

TEST_LEGS         += test-rust2
CONFORMANCE_LEGS  += $(call unless_skipped,rust2,build/conformance-rust2)
BENCH_TABLES_LEGS += generated/bench/tables/rust2/.stamp
GOLDENS_LEGS      += update-goldens-rust2
