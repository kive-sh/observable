#!/bin/sh
set -eu

test -x /bin/prometheus
test -d /prometheus
test -d /etc/prometheus

exec /bin/prometheus "$@"
