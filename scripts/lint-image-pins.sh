#!/bin/sh
# Fail when observe stack jobs use mutable image tags or Quadlet auto_update.
set -eu
root=$(CDPATH= cd "$(dirname "$0")/.." && pwd)
fail=0

for f in "$root"/kive_clickhouse/kube.yml.tpl.bt \
	"$root"/kive_prometheus/kube.yml.tpl.bt \
	"$root"/kive_node_agent/kube.yml.tpl.bt; do
	if [ ! -f "$f" ]; then
		echo "lint-image-pins: missing $f" >&2
		fail=1
		continue
	fi
	if ! grep -qE '@sha256:[0-9a-f]{64}' "$f"; then
		echo "lint-image-pins: digest pin required in $f" >&2
		fail=1
	fi
done

for f in "$root"/kive_clickhouse/job.conf.bt \
	"$root"/kive_prometheus/job.conf.bt \
	"$root"/kive_node_agent/job.conf.bt; do
	if grep -q 'auto_update(true)' "$f"; then
		echo "lint-image-pins: auto_update(true) forbidden in $f" >&2
		fail=1
	fi
done

exit "$fail"