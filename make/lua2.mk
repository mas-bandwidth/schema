# make/lua2.mk — the Lua2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.

.PHONY: test-lua2 update-goldens-lua2
test-lua2:
	go test -tags schema_leg_lua2 -count=1 ./internal/codegen/lua2/
update-goldens-lua2: ;

TEST_LEGS    += test-lua2
GOLDENS_LEGS += update-goldens-lua2
