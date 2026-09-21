.PHONY: start stop restart status fix-data-perms fix-certs-perms

fix-data-perms:
	@mkdir -p ./data/clickhouse
	@chmod 0777 ./data/clickhouse || true

fix-certs-perms:
	@for file in ./certs/server.crt ./certs/server.key ./certs/ca-trust.crt; do \
		test -f "$$file" || { echo "missing required certificate: $$file" >&2; exit 1; }; \
	done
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
