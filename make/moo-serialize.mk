# make/moo-serialize.mk — vendor serialize.moo as the moo leg's bit layer
# (docs/PORT-MOO.md).
#
# src/serialize*.moo and LICENSE of a RELEASE of mas-bandwidth/serialize.moo,
# copied verbatim into internal/codegen/moo/runtime/. runtime/SERIALIZE_PIN
# holds the tag, the commit and one sha256 per file. To bump it, edit the tag
# and the commit there and run this target: it clones the tag into
# build/serialize.moo (or uses the checkout MOO_SERIALIZE_DIR names), refuses a
# checkout whose HEAD is not the pinned commit, re-copies the files and
# rewrites their sha256 lines. TestMooRuntimeIsTheVendoredPin holds the files
# to the pin.

MOO_SERIALIZE_REPO     := https://github.com/mas-bandwidth/serialize.moo
MOO_SERIALIZE_PIN_FILE := internal/codegen/moo/runtime/SERIALIZE_PIN
MOO_SERIALIZE_RUNTIME  := internal/codegen/moo/runtime
MOO_SERIALIZE_DIR      ?= build/serialize.moo

.PHONY: vendor-serialize-moo
vendor-serialize-moo:
	@pin=$(MOO_SERIALIZE_PIN_FILE); dir="$(MOO_SERIALIZE_DIR)"; \
	tag=$$(awk '$$1 == "tag" { print $$2 }' $$pin); \
	want=$$(awk '$$1 == "commit" { print $$2 }' $$pin); \
	[ -n "$$tag" ] && [ -n "$$want" ] || { echo "vendor-serialize-moo REFUSES: $$pin names no tag or commit"; exit 1; }; \
	if [ ! -d "$$dir" ]; then \
		mkdir -p build; \
		echo "vendor-serialize-moo: cloning $(MOO_SERIALIZE_REPO) at $$tag"; \
		git clone --quiet --depth 1 --branch "$$tag" "$(MOO_SERIALIZE_REPO)" "$$dir" || exit 1; \
	fi; \
	got=$$(git -C "$$dir" rev-parse HEAD); \
	[ "$$got" = "$$want" ] || { echo "vendor-serialize-moo REFUSES: $$dir is at $$got; $$tag is pinned to $$want"; exit 1; }; \
	[ -f "$$dir/src/serialize.moo" ] || { echo "vendor-serialize-moo REFUSES: $$dir has no src/serialize.moo"; exit 1; }; \
	rm -f $(MOO_SERIALIZE_RUNTIME)/serialize*.moo $(MOO_SERIALIZE_RUNTIME)/LICENSE; \
	awk '$$1 !~ /^[0-9a-f]+$$/ || length($$1) != 64' $$pin > $$pin.tmp; \
	for f in "$$dir"/src/serialize*.moo "$$dir"/LICENSE; do \
		b=$$(basename "$$f"); \
		h=$$({ sha256sum "$$f" 2>/dev/null || shasum -a 256 "$$f"; } | cut -d" " -f1); \
		echo "$$h  $$b" >> $$pin.tmp; \
		cp "$$f" $(MOO_SERIALIZE_RUNTIME)/$$b || exit 1; \
	done; \
	mv $$pin.tmp $$pin; \
	echo "vendor-serialize-moo: wrote $$pin at $$tag ($$want)"
