.PHONY: start stop restart status fix-data-perms fix-certs-perms

fix-data-perms:
	@mkdir -p ./data/traces ./data/logs ./data/clickhouse
	# Collector runs as UID 10001; ClickHouse image uses UID 101.
	@chmod 0777 ./data ./data/traces ./data/logs || true
	@chmod 0777 ./data/clickhouse || true

fix-certs-perms:
	@for file in ./certs/server.crt ./certs/server.key ./certs/ca-trust.crt; do \
		test -f "$$file" || { echo "missing required certificate: $$file" >&2; exit 1; }; \
	done
	# ClickHouse (101) and collector (10001) both need to read the key.
	chmod 0755 ./certs
	chmod 0644 ./certs/server.crt ./certs/ca-trust.crt ./certs/server.key

start: fix-data-perms fix-certs-perms
	docker compose up -d --force-recreate --remove-orphans

stop:
	docker compose down --remove-orphans -t 60

restart: fix-data-perms fix-certs-perms
	docker compose up -d --force-recreate --remove-orphans

status:
	docker compose ps
