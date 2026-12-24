# make/python-serialize.mk — vendor serialize.py as the Python leg's bit layer
# (docs/PORT-PYTHON.md, THE BIT LAYER). Included by the Makefile's wildcard
# include; the stem has a dash, so it is a support fragment and never probed as
# a --lang port.
#
# The emitted runtime carries serialize.py as its serialize subpackage
# (internal/codegen/python/runtime/_schema/serialize), copied verbatim from a
# RELEASE of mas-bandwidth/serialize.py: SERIALIZE_PY_PIN is its tag and
# SERIALIZE_PY_COMMIT the commit that tag must resolve to (the shape of
# make/lua-serialize.mk). vendor-serialize-python clones the release into
# build/serialize.py (or uses the checkout SERIALIZE_PY_DIR names), refuses a
# checkout whose HEAD is not the pinned commit, re-copies its src/serialize/*.py
# and rewrites PYTHON_SERIALIZE_PIN: the tag, the commit and one sha256 per
# file. internal/codegen/python/serialize_vendor_test.go holds the vendored
# files to that pin and the pin to these two variables. The library's own judge
# (the family corpus, its sabotage controls and mypy --strict, under both
# pinned interpreters) runs in serialize.py's repository.

PYTHON_SERIALIZE_REPO   := https://github.com/mas-bandwidth/serialize.py
SERIALIZE_PY_PIN        := v2.3.0
SERIALIZE_PY_COMMIT     := 410987ab803052ec114da336cb8d56d4c45fd5f7
SERIALIZE_PY_DIR        ?= build/serialize.py
PYTHON_SERIALIZE_VENDOR := internal/codegen/python/runtime/_schema/serialize
PYTHON_SERIALIZE_PIN    := internal/codegen/python/runtime/SERIALIZE_PIN

.PHONY: vendor-serialize-python
vendor-serialize-python:
	@if [ ! -d $(SERIALIZE_PY_DIR) ]; then \
		mkdir -p build; \
		echo "vendor-serialize-python: cloning $(PYTHON_SERIALIZE_REPO) at $(SERIALIZE_PY_PIN)"; \
		git clone --quiet --depth 1 --branch $(SERIALIZE_PY_PIN) $(PYTHON_SERIALIZE_REPO) $(SERIALIZE_PY_DIR) || exit 1; \
	fi
	@commit=$$(git -C $(SERIALIZE_PY_DIR) rev-parse HEAD); \
	if [ "$$commit" != "$(SERIALIZE_PY_COMMIT)" ]; then \
		echo "vendor-serialize-python REFUSES: $(SERIALIZE_PY_DIR) is at $$commit; $(SERIALIZE_PY_PIN) is pinned to $(SERIALIZE_PY_COMMIT)"; \
		exit 1; \
	fi; \
	[ -f $(SERIALIZE_PY_DIR)/src/serialize/__init__.py ] || { echo "vendor-serialize-python REFUSES: $(SERIALIZE_PY_DIR) has no src/serialize/__init__.py"; exit 1; }; \
	rm -rf $(PYTHON_SERIALIZE_VENDOR) && mkdir -p $(PYTHON_SERIALIZE_VENDOR); \
	echo "# Vendored from $(PYTHON_SERIALIZE_REPO)" > $(PYTHON_SERIALIZE_PIN); \
	echo "# tag $(SERIALIZE_PY_PIN)" >> $(PYTHON_SERIALIZE_PIN); \
	echo "# commit $(SERIALIZE_PY_COMMIT)" >> $(PYTHON_SERIALIZE_PIN); \
	echo "# Rewrite with: make vendor-serialize-python (make/python-serialize.mk holds the tag and commit)" >> $(PYTHON_SERIALIZE_PIN); \
	for f in $(SERIALIZE_PY_DIR)/src/serialize/*.py; do \
		b=$$(basename "$$f"); \
		h=$$({ sha256sum "$$f" 2>/dev/null || shasum -a 256 "$$f"; } | cut -d" " -f1); \
		echo "sha256  $$h  $$b" >> $(PYTHON_SERIALIZE_PIN); \
		cp "$$f" $(PYTHON_SERIALIZE_VENDOR)/$$b || exit 1; \
	done; \
	echo "vendor-serialize-python: wrote $(PYTHON_SERIALIZE_PIN) at $(SERIALIZE_PY_PIN) ($(SERIALIZE_PY_COMMIT))"
