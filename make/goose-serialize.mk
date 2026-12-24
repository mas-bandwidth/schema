# make/goose-serialize.mk — vendor serialize.goose as the Goose leg's bit layer
# (docs/PORT-GOOSE.md, THE RUNTIME LAYOUT and THE PACKET WIRE).
#
# src/serialize*.goose of a RELEASE of mas-bandwidth/serialize.goose, copied
# verbatim into internal/codegen/goose/runtime/. runtime/SERIALIZE_PIN holds the
# repository, the tag, the commit and one sha256 per file. To bump it, edit the
# tag and the commit there and run this target: it clones the tag into
# build/serialize.goose (or uses the checkout GOOSE_SERIALIZE_DIR names),
# refuses a checkout whose HEAD is not the pinned commit, re-copies the files
# and rewrites their sha256 lines. TestGooseVendoredSerializeIsThePin holds the
# files to the pin.

GOOSE_SERIALIZE_PIN_FILE := internal/codegen/goose/runtime/SERIALIZE_PIN
GOOSE_SERIALIZE_RUNTIME  := internal/codegen/goose/runtime
GOOSE_SERIALIZE_DIR      ?= build/serialize.goose

.PHONY: vendor-serialize-goose
vendor-serialize-goose:
	@pin=$(GOOSE_SERIALIZE_PIN_FILE); dir="$(GOOSE_SERIALIZE_DIR)"; \
	repo=$$(awk '$$1 == "repository" { print $$2 }' $$pin); \
	tag=$$(awk '$$1 == "tag" { print $$2 }' $$pin); \
	want=$$(awk '$$1 == "commit" { print $$2 }' $$pin); \
	[ -n "$$repo" ] && [ -n "$$tag" ] && [ -n "$$want" ] || { echo "vendor-serialize-goose REFUSES: $$pin names no repository, tag or commit"; exit 1; }; \
	if [ ! -d "$$dir" ]; then \
		mkdir -p build; \
		echo "vendor-serialize-goose: cloning $$repo at $$tag"; \
		git clone --quiet --depth 1 --branch "$$tag" "$$repo" "$$dir" || exit 1; \
	fi; \
	got=$$(git -C "$$dir" rev-parse HEAD); \
	[ "$$got" = "$$want" ] || { echo "vendor-serialize-goose REFUSES: $$dir is at $$got; $$tag is pinned to $$want"; exit 1; }; \
	[ -f "$$dir/src/serialize.goose" ] || { echo "vendor-serialize-goose REFUSES: $$dir has no src/serialize.goose"; exit 1; }; \
	rm -f $(GOOSE_SERIALIZE_RUNTIME)/serialize*.goose; \
	grep -v '^sha256 ' $$pin > $$pin.tmp; \
	for f in "$$dir"/src/serialize*.goose; do \
		b=$$(basename "$$f"); \
		h=$$({ sha256sum "$$f" 2>/dev/null || shasum -a 256 "$$f"; } | cut -d" " -f1); \
		echo "sha256  $$h  $$b" >> $$pin.tmp; \
		cp "$$f" $(GOOSE_SERIALIZE_RUNTIME)/$$b || exit 1; \
	done; \
	mv $$pin.tmp $$pin; \
	echo "vendor-serialize-goose: wrote $$pin at $$tag ($$want)"
