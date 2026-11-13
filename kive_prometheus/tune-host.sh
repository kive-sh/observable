#!/usr/bin/env bash
# Idempotent host OS tuning for kive Prometheus workers.
# FD ceilings plus the shared kit TCP baseline.
# THP=never is applied by the Quadlet unit ExecStartPre (runs on boot too).
# Does not set vm.overcommit / dirty ratios (those are postgres/zookeeper concerns).
set -euo pipefail

SYSCTL_DROPIN="/etc/sysctl.d/99-kive-prometheus.conf"
LIMITS_DROPIN="/etc/security/limits.d/99-kive-prometheus.conf"
LEGACY_THP_SCRIPT="/usr/local/lib/kive/prometheus-thp.sh"
LEGACY_THP_SERVICE="/etc/systemd/system/kive-prometheus-thp.service"

if [ "$(id -u)" -ne 0 ]; then
  echo "tune-host.sh: host sysctl and limits skipped (rootless Podman, no passwordless sudo); apply them on the host before start" >&2
  exit 0
fi

# Previous deploys enabled a host-wide oneshot. Drop it; do not rmdir
# /usr/local/lib/kive (postgres/zookeeper may still own files there).
if command -v systemctl >/dev/null 2>&1; then
  systemctl disable --now kive-prometheus-thp.service >/dev/null 2>&1 || true
fi
rm -f "${LEGACY_THP_SERVICE}" \
  /etc/systemd/system/multi-user.target.wants/kive-prometheus-thp.service \
  "${LEGACY_THP_SCRIPT}"
if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
  systemctl daemon-reload >/dev/null 2>&1 || true
fi

cat > "${SYSCTL_DROPIN}" <<'EOF'
# kive prometheus — raise host FD ceiling for scrape / remote-write fanout
fs.file-max = 2097152
net.core.somaxconn = 4096
net.ipv4.tcp_max_syn_backlog = 4096
net.ipv4.tcp_retries2 = 5
net.ipv4.tcp_tw_reuse = 1
net.ipv4.tcp_keepalive_time = 60
net.ipv4.tcp_keepalive_intvl = 10
net.ipv4.tcp_keepalive_probes = 6
EOF

if sysctl --system >/dev/null 2>&1; then
  echo "tune-host: applied ${SYSCTL_DROPIN} via sysctl --system"
elif sysctl -p "${SYSCTL_DROPIN}" >/dev/null 2>&1; then
  echo "tune-host: applied ${SYSCTL_DROPIN} via sysctl -p"
else
  echo "tune-host: warning: wrote ${SYSCTL_DROPIN} but could not reload sysctl" >&2
fi

cat > "${LIMITS_DROPIN}" <<'EOF'
# kive prometheus — raise process FD/nproc ceilings (scrape + remote write)
* soft nofile 65536
* hard nofile 65536
* soft nproc 65536
* hard nproc 65536
EOF
echo "tune-host: wrote ${LIMITS_DROPIN}"

echo "tune-host: done (file-max=$(sysctl -n fs.file-max 2>/dev/null || echo '?'))"
