# ShellPort

Temporary HTTP API for sessions and file uploads. Command execution is pending.

## Build and run

Requires Go 1.25+ and GNU Make.

```sh
make
make test
make coverage
```

Run with explicit defaults:

```sh
./shellport --port 18080 --bind 127.0.0.1 --dir .
```

Use a dedicated upload directory. Files may have any extension or none. Each start prints a fresh token. Send it on every request as `Authorization: <token>` or `Authorization: Bearer <token>`. Ctrl+C closes sessions and invalidates the token. Uploaded files remain.

## Sessions

`POST /session` creates an in-memory session. Reuse its `session_id` until you delete it. `GET /session` lists sessions as `idle` or `running`.

Each session accepts one internal task at a time and keeps only the latest result. IDs must increase within a session. Deletion and shutdown signal cancellation and wait for active tasks to finish. Every successful `Begin` must have a matching `Finish`, including after cancellation.

`GET /session/{id}/exec` returns the latest result or `404` if none exists. `POST /session/{id}/exec` checks the request and session state. A valid, non-conflicting request returns `501 Not Implemented` without starting a task, consuming the ID or replacing the result.

## Source map

| Path | Responsibility |
|---|---|
| `main.go` | CLI flags and entry point |
| `internal/api/` | HTTP server and route registration |
| `internal/response/` | Shared JSON responses and errors |
| `internal/auth/` | Token generation and validation |
| `internal/execution/` | Execution handlers and contracts. Execution is pending. |
| `internal/session/` | Session handlers and in-memory state |
| `internal/upload/` | Upload handler, multipart validation and file storage |
| `integration/` | Binary startup and shutdown tests |

## Release builds

```sh
make release VERSION=0.1.0
```

Requires `dpkg-deb` and `sha256sum`. Writes Linux and Windows AMD64 binaries, an AMD64 Debian package, and `checksums.txt` to `dist/`.

## Agent skill

For OpenCode, copy `skills/shellport` into `~/.config/opencode/skills/`.

[Agent skill and API reference](skills/shellport/SKILL.md)
