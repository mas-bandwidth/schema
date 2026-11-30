#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
shopt -s nullglob
mkdir -p build
tmp=$(mktemp -d "$PWD/build/tmp.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
sources=(src/*.scala ../../../internal/codegen/scala/runtime/*.scala)
providers=()
test_classes=(schema.scalaport.tests.Foundation)
if [[ ${1:-} == test ]]; then
    shift
    sources+=(test/*.scala)
    testing=1
else
    testing=0
fi
if (( $# )); then
    [[ $testing == 1 && $# == 1 && $1 =~ ^[a-z][a-z0-9_]*$ && -d features/$1 ]] || exit 2
    dirs=(features/"$1")
else
    dirs=(features/*/)
fi
for dir in ${dirs[@]+"${dirs[@]}"}; do
    id=$(basename "$dir")
    sources+=("$dir"/src/*.scala)
    [[ ! -f $dir/surface ]] || providers+=("$dir/surface")
    if (( testing )); then
        [[ -f $dir/test/CodecTest.scala ]] || { echo "missing $id/test/CodecTest.scala" >&2; exit 2; }
        sources+=("$dir"/test/*.scala)
        test_classes+=("schema.scalaport.features.$id.CodecTest")
    fi
done
mkdir -p "$tmp/resources/META-INF/services"
if (( ${#providers[@]} )); then
    awk 'NF' "${providers[@]}" > "$tmp/resources/META-INF/services/schema.scalaport.Surface"
fi
jvm=(--jvm 21)
if [[ -n ${JAVA_HOME:-} ]]; then
    jvm=(--java-home "$JAVA_HOME")
fi
"${SCALA_CLI:-scala-cli}" --power package --server=false "${jvm[@]}" --scala 3.10.1 \
    --assembly --preamble=false --workspace "$tmp/work" --resource-dir "$tmp/resources" \
    --main-class schema.scalaport.Driver -o "$tmp/schema.jar" "${sources[@]}"
if (( testing )); then
    cd ../../..
    for cls in "${test_classes[@]}"; do
        "${JAVA_HOME:+$JAVA_HOME/bin/}java" -ea -cp "$tmp/schema.jar" "$cls"
    done
else
    mv "$tmp/schema.jar" build/schema.jar
fi
