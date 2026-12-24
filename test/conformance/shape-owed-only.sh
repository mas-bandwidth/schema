#!/bin/sh
# A harness run narrowed on purpose (one surface, or no generated codec at
# all) leaves write-refusal-shape unanswered, and the harness reds that for
# every leg whose writers refuse in every build (harness/run.go, shapeOwed;
# docs/SPEC-CONFORMANCE.md DW-TABLE-SHAPE). This says whether that debt is the
# run's ONLY failure: exit 0 when the log's FAILURES are exactly the leg's one
# shape-owed line, 1 with every other line printed when they are not.
#
# With `empty` the run had no codec at all, and the harness's line saying the leg
# answered nothing (harness/run.go) is owed too, once. Without it that line is
# a failure like any other.
#
# usage: shape-owed-only.sh <lang> <harness run log> [empty]
set -eu
lang=$1 log=$2 empty=${3:-}
case "$empty" in '' | empty) ;; *) echo "shape-owed-only: unknown mode $empty" >&2; exit 2 ;; esac
awk -v empty="$empty" -v none="  $lang / wire: the leg answered no case on any surface: " -v owed="  $lang / write-refusal-shape: $lang refuses in every build and owes every write-refusal-shape case" '
	$0 == "FAILURES" { inside = 1; next }
	!inside || /^[[:space:]]*$/ { next }
	index($0, owed) == 1 { seen++; next }
	empty != "" && index($0, none) == 1 { nothing++; next }
	{ print; other++ }
	END {
		if (!inside) { print "the run printed no FAILURES section"; exit 1 }
		if (seen != 1) { print "the run named the shape debt " seen + 0 " times, want 1"; exit 1 }
		if (empty != "" && nothing != 1) { print "the run did not say the leg answered nothing"; exit 1 }
		exit other > 0
	}
' "$log"
