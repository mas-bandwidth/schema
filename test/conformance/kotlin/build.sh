#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
shopt -s nullglob
mkdir -p build
tmp=$(mktemp -d build/tmp.XXXXXX)
trap 'rm -rf "$tmp"' EXIT
sources=(src/*.kt ../../../internal/codegen/kotlin/runtime/*.kt)
providers=()
if (( $# )); then
    [[ $# == 1 && $1 =~ ^[a-z][a-z0-9_]*$ && -d features/$1/src ]] || exit 2
    sources+=(features/"$1"/src/*.kt)
    [[ ! -f features/$1/surface ]] || providers+=(features/"$1"/surface)
else
    sources+=(features/*/src/*.kt)
    providers=(features/*/surface)
fi
"${KOTLINC:-kotlinc}" -jvm-target 21 "${sources[@]}" -include-runtime -d "$tmp/schema.jar"
if (( ${#providers[@]} )); then
    mkdir -p "$tmp/META-INF/services"
    awk 'NF' "${providers[@]}" > "$tmp/META-INF/services/schema.kotlin.Surface"
    "${JAVA_HOME:+$JAVA_HOME/bin/}jar" uf "$tmp/schema.jar" -C "$tmp" META-INF/services
fi
mv "$tmp/schema.jar" "${SCHEMA_KOTLIN_JAR:-build/schema.jar}"
