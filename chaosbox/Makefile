.PHONY: start stop restart status

start:
	mkdir -p data logs
	chown -R 100:101 data logs
	docker compose up -d --force-recreate --remove-orphans

stop:
	docker compose down --remove-orphans

restart: stop start

status:
	docker compose ps
