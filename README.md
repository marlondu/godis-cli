# godis-cli

A small Redis command-line client written in Go.

## Requirements

Go 1.27+ (or a prebuilt binary from the [releases page](https://github.com/marlondu/godis-cli/releases)).

## Install

```sh
go install github.com/marlondu/godis-cli@latest
```

Or build from a checkout:

```sh
go build -o godis-cli .
```

`install.sh` links a locally built `./godis-cli` into `/usr/local/bin` (usually needs `sudo`).

## Usage

```
godis-cli [arguments] <command>

Commands:
  add(a)    add a new redis server
  list(l)   list all servers
  update(u) update a server
  remove(r) remove a server
  conn(c)   connect to a server
  info(i)   show a saved server's configuration

Arguments:
  -n  server name (required for conn/info)
  -h  host (required for add)
  -p  port (default 6379)
  -a  password

Examples:
  godis-cli -n local -h 127.0.0.1 -p 6379 add
  godis-cli list
  godis-cli -n local info
  godis-cli -n local conn
  godis-cli -n local remove
```

In the interactive `conn` shell, type a Redis command and press Enter; type `exit` or `quit` to leave.

Servers are saved as JSON in `~/.godis-cli/servers.json`, for example:

```json
[
  {
    "name": "local",
    "host": "127.0.0.1",
    "port": 6379,
    "auth": "W4VeHUUmUvcx2gkUtfpQtA=="
  }
]
```

Older `cli.cache` files (in `~/.godis-cli/` or `~/godis-cli/`) are still read, but new writes always go to `servers.json`. Passwords are AES-encrypted with a key compiled into the binary — this only obfuscates them, it is not secure storage.

## Development

```sh
go test ./...
go vet ./...
```
