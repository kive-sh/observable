.PHONY: start stop restart status fix-data-perms fix-certs-perms

fix-data-perms:
	@mkdir -p ./data
	@chmod 0755 ./data || true

fix-certs-perms:
	@test -f ./certs/ca-trust.crt || { echo "missing ./certs/ca-trust.crt (deploy stages trust bundle)" >&2; exit 1; }
	@chmod 0644 ./certs/ca-trust.crt

start: fix-data-perms fix-certs-perms
	docker compose up -d --force-recreate --remove-orphans

stop:
	docker compose down --remove-orphans -t 20

restart: fix-data-perms fix-certs-perms
	docker compose up -d --force-recreate --remove-orphans

status:
	docker compose ps
