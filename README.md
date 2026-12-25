# port-app

A minimal Go HTTP server that displays a message in the browser on a chosen port.

## Build

Requires Go 1.26 or later (from [go.mod](go.mod)).

```bash
make
```

This writes the `./port-app` binary in the project directory.

## Launch

Run the built binary:

```bash
./port-app -port 8080 -message "Hello from port-app"
```

Or run it without building first:

```bash
go run . -port 8080 -message "Hello from port-app"
```

Open `http://localhost:8080` (or the port you passed) in a browser. The server only handles `GET /`; other paths return `404`. Stop it with `Ctrl+C`.

## Flags

- `-port`: Port to listen on, `1` to `65535`. Default is `8080`.
- `-message`: Text displayed on the page (HTML-escaped). Default is `Hello, World!`.

Run `./port-app -h` to print flag help.

## Other make targets

- `make test`: Run `go test ./...`.
- `make clean`: Delete the `./port-app` binary.

## Network note

The server binds `:<port>` (all interfaces), not just `localhost`. Use a firewall if you are on a shared network.
