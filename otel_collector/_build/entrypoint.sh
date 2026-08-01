#!/bin/sh
set -eu

test -x /otelcol-contrib

exec /otelcol-contrib "$@"
