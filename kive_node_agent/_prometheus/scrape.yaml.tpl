- job_name: kive:job
  metrics_path: /metrics
  scheme: http
  sample_limit: 50000
  body_size_limit: 20MB
  static_configs:
    - targets:
        - kive:port/{{ .Job }}_port_metrics
      labels:
        kive_job: kive:job
