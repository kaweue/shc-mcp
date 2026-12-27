# shc-mcp

Control lights and smart plugs on a Bosch Smart Home Controller from the command
line, or let an AI assistant do it through the
[Model Context Protocol](https://modelcontextprotocol.io). It talks to the
controller directly over the local network.

This is an unofficial hobby project. It is not affiliated with, endorsed by or
supported by Bosch.

> **Status:** early. Tested with a Controller II, a compact smart plug and a light
> on a Light/Shutter Control II. Dimmers, first-generation light switches and
> first-generation controllers are untested.

## Install

Requires Go 1.26 or later:

```sh
go install github.com/kaweue/shc-mcp/cmd/shc-mcp@latest
```

This puts `shc-mcp` in Go's program folder, usually `~/go/bin`, which must be on
your `PATH`.

Install and pair it on every computer that should use it. The computer must be
able to reach the controller over the local network, so cloud sessions of an
assistant cannot use it.

## Pair with your controller

You need the controller's IP address, the system password chosen when it was
set up, and access to the button on its front.

```sh
shc-mcp pair --host 192.0.2.10
```

When it asks you to, press the button: briefly on a Controller II, or until the
LEDs flash on a first-generation controller.

To pass the password without a prompt, add `--password 'YOUR_PASSWORD'`. Keep the
single quotes, or the shell may change special characters. Typed that way, the
password ends up in your shell history.

This creates a client certificate and registers it with the controller, under an
ID that is unique to this computer. The password is not stored. The certificate,
its private key and the controller's address are kept in `~/.config/shc-mcp`.
Keep the private key secret: with it, anyone on your network can control your
devices.

## Use the command line

```sh
shc-mcp plug list
shc-mcp plug on "Desk lamp"
shc-mcp plug off "Desk lamp"
shc-mcp light list
shc-mcp light on "Ceiling"
shc-mcp light off "Ceiling"
shc-mcp device list
```

## Use it as an MCP server

`shc-mcp mcp` serves MCP on standard input and output. To add it to
Claude Code:

```sh
claude mcp add --scope user shc -- shc-mcp mcp
```

| Tool | Purpose |
|---|---|
| `list_smart_plugs` | List plugs with room, availability and state |
| `set_smart_plug` | Turn one plug on or off |
| `list_lights` | List lights with room, availability and state |
| `set_light` | Turn one light on or off |

Switching a plug cuts or restores power to whatever is connected to it. Think
twice before letting an assistant do that unattended.

## Development

```sh
go build -o shc-mcp ./cmd/shc-mcp
go test ./...
```

| Package | Responsibility |
|---|---|
| `cmd/shc-mcp` | Entry point; only starts the command line interface |
| `internal/cli` | Commands, one per file |
| `internal/mcpserver` | MCP tools, one per file |
| `internal/smarthome` | Application logic, independent of how it is called |
| `internal/shc` | Client for the controller's local API |
| `internal/config` | Settings and client certificate on disk |

`cli` and `mcpserver` both call `smarthome`, which reaches the controller
through an interface. Another front end, such as an HTTP API, would be one more
package next to them.

The API client is written by hand on purpose. Bosch publishes OpenAPI files, but
[its terms](https://github.com/BoschSmartHome/bosch-shc-api-docs#terms-and-conditions)
do not allow sharing modified or derived versions of its documentation, which
generated code may well be.

Conventions are in [AGENTS.md](AGENTS.md), for people and coding agents alike.

## License

The code is under the [MIT License](LICENSE). Separately, Bosch's
[terms](https://github.com/BoschSmartHome/bosch-shc-api-docs#terms-and-conditions)
allow only private, non-commercial use of the controller's local API.
