### ping

```bash
curl -sS --cacert {{ca}} --cert {{cert}} --key {{key}} \
  --user '{{user}}:{{password}}' "https://{{host}}:{{port}}/ping"
```

### SQL over HTTPS

```bash
curl -sS --cacert {{ca}} --cert {{cert}} --key {{key}} \
  --user '{{user}}:{{password}}' "https://{{host}}:{{port}}/" --data-binary "SELECT version()"
```

### clickhouse-client (in container)

```bash
podman exec -it <container> connect
```