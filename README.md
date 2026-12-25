# port-app

A minimal Go HTTP server that displays a message in the browser on a chosen port.

## Build

Requires Go 1.26 or later (from [go.mod](go.mod)).

```bash
make
```

This writes the `./bin/port-app` binary.

## Launch

Run the built binary:

```bash
./bin/port-app -port 8080 -message "Hello from port-app"
```

Or run it without building first:

```bash
go run . -port 8080 -message "Hello from port-app"
```

Open `http://localhost:8080` (or the port you passed) in a browser. The server only handles `GET /`; other paths return `404`. Stop it with `Ctrl+C`.

## Flags

- `-port`: Port to listen on, `1` to `65535`. Default is `8080`.
- `-message`: Text displayed on the page (HTML-escaped). Default is `Hello, World!`.

Run `./bin/port-app -h` to print flag help.

## Run behind Caddy

[caddy/compose.yaml](caddy/compose.yaml) and [caddy/Caddyfile](caddy/Caddyfile) expose three `port-app` instances on port `8080`:

- `http://localhost:8080/app1` proxies to `127.0.0.1:8081`
- `http://localhost:8080/app2` proxies to `127.0.0.1:8082`
- `http://localhost:8080/app3` proxies to `127.0.0.1:8083`

Caddy strips the `/app1`, `/app2`, and `/app3` prefixes with `handle_path` before forwarding, so `port-app` receives `GET /`. Unmatched paths return `404`.

Start the instances and Caddy (use `docker compose` if your Docker installation has the Compose plugin):

```bash
./bin/port-app -port 8081 -message "App 1" &
./bin/port-app -port 8082 -message "App 2" &
./bin/port-app -port 8083 -message "App 3" &
docker-compose -f caddy/compose.yaml up -d
```

Caddy does not watch `Caddyfile` for changes. After editing it, reload via the admin API on port `2019` (use `--data-binary` so newlines stay intact; success returns an empty `200`):

```bash
curl -X POST http://localhost:2019/load \
  -H "Content-Type: text/caddyfile" \
  --data-binary @caddy/Caddyfile
```

You can also restart the container instead:

```bash
docker-compose -f caddy/compose.yaml restart caddy
```

Stop Caddy with:

```bash
docker-compose -f caddy/compose.yaml down
```

[caddy/compose.yaml](caddy/compose.yaml) uses `network_mode: host`, which is Linux-specific. It avoids Docker bridge firewall timeouts when Caddy connects to host ports, and binds Caddy's JSON admin API on `127.0.0.1:2019`. Port `2019` is for CLI and API calls (not a browser UI; opening it in a browser returns `403`/`400`).

## Other make targets

- `make test`: Run `go test ./...`.
- `make clean`: Run the `clean` target in [Makefile](Makefile).

## Network note

The server binds `:<port>` (all interfaces), not just `localhost`. Use a firewall if you are on a shared network.
