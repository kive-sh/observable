basic_auth_users:
  {{ getSecret "admin_username" 0 }}: {{ getSecret "admin_password_bcrypt" 0 }}
  {{ getSecret "observe_username" 0 }}: {{ getSecret "observe_password_bcrypt" 0 }}

tls_server_config:
  cert_file: /etc/prometheus/certs/server.crt
  key_file: /etc/prometheus/certs/server.key
  client_ca_file: /etc/prometheus/certs/ca-trust.crt
  client_auth_type: VerifyClientCertIfGiven
  min_version: TLS12
