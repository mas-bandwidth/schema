# make/typescript.mk — the TYPESCRIPT leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# The TypeScript backend is a FOUNDATION (internal/codegen/typescript): the
# packet surface carries bool, bits(N), bare uint8..uint64, const, reserved and
# align, and the table surface carries Form-1 / Form-3 shells over bool and
# bare scalar slots. The schema_leg_typescript tag keeps compiler/target_typescript.go
# out of the builtins until the port reaches parity.

.PHONY: test-typescript update-goldens-typescript
test-typescript:
	go test -tags schema_leg_typescript -count=1 ./internal/codegen/typescript/...
update-goldens-typescript: ;
build/conformance-typescript: ;
generated/bench/tables/typescript/.stamp: ;

TEST_LEGS         += test-typescript
CONFORMANCE_LEGS  += $(call unless_skipped,typescript,build/conformance-typescript)
BENCH_TABLES_LEGS += generated/bench/tables/typescript/.stamp
GOLDENS_LEGS      += update-goldens-typescript
