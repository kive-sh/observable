.PHONY: start stop restart fix-data-perms

fix-data-perms:
	@mkdir -p ./data/traces ./data/logs ./data/clickhouse
	# Collector runs as UID 10001; ClickHouse image uses UID 101.
	@chmod 0777 ./data ./data/traces ./data/logs || true
	@chmod 0777 ./data/clickhouse || true

start: fix-data-perms
	docker compose up -d --force-recreate --remove-orphans

stop:
	docker compose down --remove-orphans

restart: fix-data-perms
	docker compose up -d --force-recreate --remove-orphans
