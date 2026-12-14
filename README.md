# ShellPort

Temporary Linux administration service. The current build prints a development message and exits.

## Build and run

Requires Go 1.22 or later.

```sh
go build -o shellport .
./shellport
```

Install from source with `go install .`.

For OpenCode, copy `skills/shellport` into `~/.config/opencode/skills/`.

[Agent skill and API reference](skills/shellport/SKILL.md)
