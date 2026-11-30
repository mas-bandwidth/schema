# make/go2.mk — the GO2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# The emitter is the foundation slice (bool + uint8..uint64 packet/table
# scalars): `make test-go2` is the fixture. The schema_leg_go2 build tag keeps
# compiler/target_go2.go out of the builtins until the packet surface has
# claims; `go build -tags schema_leg_go2` is `schema generate --lang go2`.

.PHONY: test-go2 update-goldens-go2
test-go2:
	go test ./internal/codegen/go2 -count=1
update-goldens-go2: ;
build/conformance-go2: ;
generated/bench/tables/go2/.stamp: ;

TEST_LEGS         += test-go2
CONFORMANCE_LEGS  += $(call unless_skipped,go2,build/conformance-go2)
BENCH_TABLES_LEGS += generated/bench/tables/go2/.stamp
GOLDENS_LEGS      += update-goldens-go2
