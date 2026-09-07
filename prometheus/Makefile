.PHONY: start stop restart status fix-data-perms fix-certs-perms tune-host

tune-host:
	@chmod 0755 ./tune-host.sh
	@./tune-host.sh

fix-data-perms:
	mkdir -p ./data/prometheus
	chmod 0755 ./data ./data/prometheus || true

fix-certs-perms:
	@for file in ./certs/server.crt ./certs/server.key ./certs/ca-trust.crt; do \
		test -f "$$file" || { echo "missing required certificate: $$file" >&2; exit 1; }; \
	done
	chmod 0755 ./certs
	chmod 0644 ./certs/server.crt ./certs/ca-trust.crt
	chmod 0600 ./certs/server.key

# Always force-recreate: deploy rsync can replace ./data or ./certs under a
# running container, leaving Docker mounts on deleted inodes (`…//deleted`).
start: tune-host fix-data-perms fix-certs-perms
	docker compose up -d --force-recreate --remove-orphans

stop:
	docker compose down --remove-orphans -t 60

restart: tune-host fix-data-perms fix-certs-perms
	docker compose up -d --force-recreate --remove-orphans

status:
	docker compose ps
