#!/usr/bin/env bash
# Idempotent host OS tuning for kive Prometheus workers.
# Scoped to Prometheus needs only: FD ceilings + THP off for TSDB mmap paths.
# Does not set vm.overcommit / dirty ratios (those are postgres/zookeeper concerns).
set -euo pipefail

SYSCTL_DROPIN="/etc/sysctl.d/99-kive-prometheus.conf"
LIMITS_DROPIN="/etc/security/limits.d/99-kive-prometheus.conf"
THP_SCRIPT="/usr/local/lib/kive/prometheus-thp.sh"
THP_SERVICE="/etc/systemd/system/kive-prometheus-thp.service"

if [ "$(id -u)" -ne 0 ]; then
  echo "tune-host.sh: must run as root (make start uses sudo on kive workers)" >&2
  exit 1
fi

apply_thp() {
  local base enabled defrag
  for base in /sys/kernel/mm/transparent_hugepage /sys/kernel/mm/redhat_transparent_hugepage; do
    enabled="${base}/enabled"
    defrag="${base}/defrag"
    if [ -w "${enabled}" ]; then
      echo never > "${enabled}" || true
      echo "tune-host: THP enabled=$(cat "${enabled}" 2>/dev/null || true)"
    fi
    if [ -w "${defrag}" ]; then
      echo never > "${defrag}" || true
      echo "tune-host: THP defrag=$(cat "${defrag}" 2>/dev/null || true)"
    fi
  done
}

install_thp_persistence() {
  mkdir -p "$(dirname "${THP_SCRIPT}")"
  cat > "${THP_SCRIPT}" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
for base in /sys/kernel/mm/transparent_hugepage /sys/kernel/mm/redhat_transparent_hugepage; do
  [ -w "${base}/enabled" ] && echo never > "${base}/enabled" || true
  [ -w "${base}/defrag" ] && echo never > "${base}/defrag" || true
done
EOF
  chmod 0755 "${THP_SCRIPT}"

  if command -v systemctl >/dev/null 2>&1 && [ -d /etc/systemd/system ]; then
    cat > "${THP_SERVICE}" <<EOF
[Unit]
Description=Disable Transparent Huge Pages for kive Prometheus
After=local-fs.target
DefaultDependencies=no

[Service]
Type=oneshot
ExecStart=${THP_SCRIPT}
RemainAfterExit=yes

[Install]
WantedBy=multi-user.target
EOF
    systemctl daemon-reload >/dev/null 2>&1 || true
    systemctl enable --now kive-prometheus-thp.service >/dev/null 2>&1 || true
    echo "tune-host: installed systemd oneshot kive-prometheus-thp.service"
  else
    echo "tune-host: no systemd; THP will be reapplied on each make start"
  fi
}

cat > "${SYSCTL_DROPIN}" <<'EOF'
# kive prometheus — raise host FD ceiling for scrape / remote-write fanout
fs.file-max = 2097152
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

apply_thp
install_thp_persistence

echo "tune-host: done (file-max=$(sysctl -n fs.file-max 2>/dev/null || echo '?'))"
