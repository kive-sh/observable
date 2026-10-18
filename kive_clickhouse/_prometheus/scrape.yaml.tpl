- job_name: kive:job
  metrics_path: /metrics
  scheme: http
  static_configs:
    - targets:
        - kive:port/{{ .Job }}_port_metrics
      labels:
        kive_job: kive:job

- job_name: {{ .Job }}_backup
  metrics_path: /metrics
  scheme: http
  scrape_timeout: 10s
  static_configs:
    - targets:
        - kive:port/{{ .Job }}_port_backup
      labels:
        kive_job: {{ .Job }}
        kive_component: backup
