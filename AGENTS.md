# Working on shc-mcp

A command line tool and MCP server for lights and smart plugs on a Bosch Smart Home
Controller. See the package table in [README.md](README.md) for the code layout.

## Rules

- Never switch, pair or change real devices unless the user asks for that
  specific action. Automated tests must use fakes.
- Do not generate code from Bosch's OpenAPI files or copy them here. Their
  licence does not allow sharing derived versions.
- Never commit addresses, controller or device IDs, certificates or passwords.
  Use `192.0.2.x` addresses in examples.
- Do not weaken the checks in `internal/shc/tls.go`. They ensure that the system
  password only goes to the user's own controller.

## Conventions

- Business logic belongs in `internal/smarthome`. `internal/cli` and
  `internal/mcpserver` only translate input and output.
- One file per command and per MCP tool. Add commands to their parent command,
  and tools to `New` in `internal/mcpserver/server.go`.
- When adding a tool, set its read-only and destructive hints, and check whether
  the server instructions in `server.go` still fit.
- Update the README when commands, tools or setup steps change.

## Before committing

```sh
gofmt -l .
go mod tidy -diff
go vet ./...
go test -race ./...
```

`gofmt` and `go mod tidy` must print nothing.

## Controller quirks

- A Controller II enters pairing mode on a short button press. Outside pairing
  mode it aborts the TLS handshake on port 8443.
- `401` when registering means that the system password is wrong.
- Switching is accepted before it has happened, so read the state back.
- IDs of child devices contain `#`, which must be escaped in URLs.
- Plugs, lights and relays all have a `PowerSwitch` service, so they are told
  apart by model. See `kind` in `internal/smarthome/switchables.go`.
- A light module is a parent device without a switch. Its outputs are child
  devices, and those are the lights.
