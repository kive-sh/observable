#!/bin/sh
set -eu

test -x /usr/bin/coroot-node-agent

exec /usr/bin/coroot-node-agent "$@"
