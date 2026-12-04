# AGENTS.md

## Build & test
- Go modules: `go.mod` declares `github.com/marlondu/godis-cli`, `go 1.27`, and `github.com/gomodule/redigo v1.9.3` (the maintained fork; the code used the old `garyburd` path until it was modernized). No GOPATH setup needed.
- Verify with `go test ./...`, `go vet ./...`, `go build -o godis-cli .`. All pass as committed. Tests are pure unit tests — no Redis server required.
- `cmd.go` exposes `run(args []string, out io.Writer) error` for testing CLI dispatch without touching the real home directory; `main` only handles exit status.

## Structure
- `internal/core/` is import-restricted: `serv.go` owns the `Store` (lazy-loaded JSON at `~/.godis-cli/servers.json`), `encrypt.go` owns password crypto, `exec.go` owns the interactive Redis REPL. `internal/core/encrypt.go` was formerly misspelled `encypt.go`.

## Behavior worth knowing before changing it
- Saved servers are a JSON array in `~/.godis-cli/servers.json`. `NewStoreAt` allows custom paths in tests.
- The AES key/IV in `internal/core/encrypt.go` are fixed for compatibility with existing saved passwords; changing them makes old passwords undecryptable. They obfuscate, they do not secure.
- `update` keeps the stored port unless `-p` is explicitly passed (`core.KeepPort` sentinel); `remove` requires `-n` and/or `-h` and refuses to wipe the whole list. `info` is a real subcommand now.
- `install.sh` symlinks an already-built `./godis-cli` into `/usr/local/bin`; it needs write access there.

## References
- `README.md` documents commands and install; keep it in sync when changing CLI flags or behavior.
