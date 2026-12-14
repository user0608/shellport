# ShellPort

Give AI agents temporary access to your machines to configure software, troubleshoot issues, and automate tasks through an authenticated HTTP API.

**You decide when access starts and when it ends.**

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

ShellPort logs each command once (up to 120 characters), then its status, exit code and duration. Use `-v` or `--verbose` for untruncated commands. Both modes hide common credential patterns, but other sensitive arguments may appear. Use `-V` or `--version` to print the version.

## Sessions

Commands run without interactive input: stdin returns EOF and the operator's terminal is not inherited. There is no execution deadline by default. Start ShellPort with `--timeout 30m` to limit each command to 30 minutes (`0` disables the limit). A timeout returns HTTP `504` and leaves the session available. `DELETE /session/{id}` cancels active work and removes the session.

`POST /session` creates an in-memory session. Reuse its `session_id` until you delete it. `GET /session` lists sessions as `idle` or `running`.

Each session accepts one internal task at a time and keeps only the latest result. IDs must increase within a session. Deletion and shutdown signal cancellation and wait for active tasks to finish. Every successful `Begin` must have a matching `Finish`, including after cancellation.

`POST /session/{id}/exec` runs a command and returns its result. `GET /session/{id}/exec` returns the latest execution state or `404` if none exists.

## Source map

| Path | Responsibility |
|---|---|
| `main.go` | CLI flags and entry point |
| `internal/api/` | HTTP server and route registration |
| `internal/response/` | Shared JSON responses and errors |
| `internal/auth/` | Token generation and validation |
| `internal/execution/` | Command execution and result handling |
| `internal/session/` | Session handlers and in-memory state |
| `internal/upload/` | Upload handler, multipart validation and file storage |
| `integration/` | Binary startup and shutdown tests |

## Release builds

```sh
make release VERSION=0.1.0
```

Requires `dpkg-deb` and `sha256sum`. Writes Linux and Windows AMD64 binaries, an AMD64 Debian package, and `checksums.txt` to `dist/`.

To publish a new version, commit and push to `master`, then run from a clean checkout:

```sh
make publish VERSION=0.1.1
```

Use a new `X.Y.Z` version without the `v` prefix. The target checks that HEAD matches `origin/master` and creates the remote tag `vX.Y.Z`. GitHub Actions runs `make release`, verifies the checksums, and publishes all four files with generated release notes. Check the **Release** workflow in Actions for the result. If a build fails, rerun the failed jobs for that tag.

## Agent skill

Install the ShellPort skill for your AI agent:

```sh
npx skills add user0608/shellport@shellport
```

[Agent skill and API reference](skills/shellport/SKILL.md)
