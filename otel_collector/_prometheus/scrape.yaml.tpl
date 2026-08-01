- job_name: kive:job
  metrics_path: /metrics
  scheme: http
  static_configs:
    - targets:
        - kive:port/{{ .Job }}_port_metrics
      labels:
        kive_job: kive:job
