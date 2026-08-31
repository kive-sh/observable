- job_name: kive:job
  metrics_path: /metrics
  scheme: http
  static_configs:
    - targets:
        - kive:port/{{ .Job }}_port_metrics
      labels:
        kive_job: kive:job
- job_name: {{ .Job }}_log_errors
  metrics_path: /metrics
  scheme: http
  static_configs:
    - targets:
        - kive:port/{{ .Job }}_port_log_metrics
      labels:
        kive_job: {{ .Job }}_log_errors
- job_name: {{ .Job }}_clickhouse
  metrics_path: /metrics
  scheme: http
  static_configs:
    - targets:
        - kive:port/{{ .Job }}_port_clickhouse_metrics
      labels:
        kive_job: {{ .Job }}_clickhouse
