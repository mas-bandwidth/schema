#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
cd "$here"
shopt -s nullglob
tests=(test/*.kt)
if (( $# )); then
    [[ $# == 1 && $1 =~ ^[a-z][a-z0-9_]*$ ]] || exit 2
    selected=(features/"$1"/test/*.kt)
    (( ${#selected[@]} )) || { echo "no tests for $1" >&2; exit 2; }
    tests+=("${selected[@]}")
else
    tests+=(features/*/test/*.kt)
fi
mkdir -p build
tmp=$(mktemp -d build/test.XXXXXX)
trap 'rm -rf "$tmp"' EXIT
export SCHEMA_KOTLIN_JAR="$here/$tmp/schema.jar"
./build.sh "$@"
"${KOTLINC:-kotlinc}" -jvm-target 21 -cp "$SCHEMA_KOTLIN_JAR" "${tests[@]}" -d "$tmp/tests.jar"
cd ../..
for source in "${tests[@]}"; do
    pkg=$(awk '$1=="package" {print $2; exit}' "$here/$source")
    class=$(basename "$source" .kt)Kt
    "${JAVA_HOME:+$JAVA_HOME/bin/}java" -ea -cp "$SCHEMA_KOTLIN_JAR:$here/$tmp/tests.jar" "$pkg.$class"
done
