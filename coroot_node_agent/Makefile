.PHONY: start stop restart status fix-data-perms

fix-data-perms:
	@mkdir -p ./data
	@chmod 0755 ./data || true

start: fix-data-perms
	docker compose up -d --force-recreate --remove-orphans

stop:
	docker compose down --remove-orphans -t 30

restart: fix-data-perms
	docker compose up -d --force-recreate --remove-orphans

status:
	docker compose ps
