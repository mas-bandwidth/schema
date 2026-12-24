# make/ruby-serialize.mk — vendor serialize.rb as the Ruby leg's bit layer
# (docs/PORT-RUBY.md, THE BIT LAYER). Included by the Makefile's wildcard
# include; the stem has a dash, so it is a support fragment and never probed as
# a --lang port.
#
# The emitted runtime carries serialize.rb beside _schema.rb
# (internal/codegen/ruby/runtime/serialize.rb and runtime/serialize/core.rb),
# copied verbatim from a RELEASE of mas-bandwidth/serialize.rb:
# SERIALIZE_RB_PIN is its tag and SERIALIZE_RB_COMMIT the commit that tag must
# resolve to (the shape of make/lua-serialize.mk). vendor-serialize-ruby clones
# the release into build/serialize.rb (or uses the checkout SERIALIZE_RB_DIR
# names), refuses a checkout whose HEAD is not the pinned commit, re-copies its
# lib/ and rewrites RUBY_SERIALIZE_PIN: the tag, the commit and one sha256 per
# file. internal/codegen/ruby/serialize_vendor_test.go holds the vendored files
# to that pin and the pin to these two variables. The library's own judge (the
# family corpus, its sabotage controls and RuboCop, under both pinned
# interpreters) runs in serialize.rb's repository.

RUBY_SERIALIZE_REPO   := https://github.com/mas-bandwidth/serialize.rb
SERIALIZE_RB_PIN      := v2.3.0
SERIALIZE_RB_COMMIT   := f4cc1f41867dd7bcd3ea87edaeb281c9e9da66fe
SERIALIZE_RB_DIR      ?= build/serialize.rb
RUBY_SERIALIZE_VENDOR := internal/codegen/ruby/runtime
RUBY_SERIALIZE_PIN    := internal/codegen/ruby/runtime/SERIALIZE_PIN

.PHONY: vendor-serialize-ruby
vendor-serialize-ruby:
	@if [ ! -d $(SERIALIZE_RB_DIR) ]; then \
		mkdir -p build; \
		echo "vendor-serialize-ruby: cloning $(RUBY_SERIALIZE_REPO) at $(SERIALIZE_RB_PIN)"; \
		git clone --quiet --depth 1 --branch $(SERIALIZE_RB_PIN) $(RUBY_SERIALIZE_REPO) $(SERIALIZE_RB_DIR) || exit 1; \
	fi
	@commit=$$(git -C $(SERIALIZE_RB_DIR) rev-parse HEAD); \
	if [ "$$commit" != "$(SERIALIZE_RB_COMMIT)" ]; then \
		echo "vendor-serialize-ruby REFUSES: $(SERIALIZE_RB_DIR) is at $$commit; $(SERIALIZE_RB_PIN) is pinned to $(SERIALIZE_RB_COMMIT)"; \
		exit 1; \
	fi; \
	[ -f $(SERIALIZE_RB_DIR)/lib/serialize.rb ] || { echo "vendor-serialize-ruby REFUSES: $(SERIALIZE_RB_DIR) has no lib/serialize.rb"; exit 1; }; \
	rm -rf $(RUBY_SERIALIZE_VENDOR)/serialize.rb $(RUBY_SERIALIZE_VENDOR)/serialize; \
	mkdir -p $(RUBY_SERIALIZE_VENDOR)/serialize; \
	echo "# Vendored from $(RUBY_SERIALIZE_REPO)" > $(RUBY_SERIALIZE_PIN); \
	echo "# tag $(SERIALIZE_RB_PIN)" >> $(RUBY_SERIALIZE_PIN); \
	echo "# commit $(SERIALIZE_RB_COMMIT)" >> $(RUBY_SERIALIZE_PIN); \
	echo "# Rewrite with: make vendor-serialize-ruby (make/ruby-serialize.mk holds the tag and commit)" >> $(RUBY_SERIALIZE_PIN); \
	for f in $(SERIALIZE_RB_DIR)/lib/serialize.rb $(SERIALIZE_RB_DIR)/lib/serialize/*.rb; do \
		rel=$${f#$(SERIALIZE_RB_DIR)/lib/}; \
		h=$$({ sha256sum "$$f" 2>/dev/null || shasum -a 256 "$$f"; } | cut -d" " -f1); \
		echo "sha256  $$h  $$rel" >> $(RUBY_SERIALIZE_PIN); \
		cp "$$f" "$(RUBY_SERIALIZE_VENDOR)/$$rel" || exit 1; \
	done; \
	echo "vendor-serialize-ruby: wrote $(RUBY_SERIALIZE_PIN) at $(SERIALIZE_RB_PIN) ($(SERIALIZE_RB_COMMIT))"
