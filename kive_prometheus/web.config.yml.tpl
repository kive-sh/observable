basic_auth_users:
  {{ getSecret "admin_username" }}: {{ getSecret "admin_password_bcrypt" }}

tls_server_config:
  cert_file: /etc/prometheus/certs/server.crt
  key_file: /etc/prometheus/certs/server.key
  min_version: TLS12
