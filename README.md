# ShellPort

Temporary server administration service under development. The current CLI supports help and version reporting only.

## Build and run

Requires Go 1.22+ and GNU Make.

```sh
make
./shellport --version
make install
```

Planned usage with explicit defaults:

```sh
shellport --port 18080 --bind 127.0.0.1 --dir .
```

## Release builds

```sh
make release VERSION=0.1.0
```

Requires `dpkg-deb` and `sha256sum`. Writes six binaries, two Debian packages, and `checksums.txt` to `dist/`.

## Agent skill

For OpenCode, copy `skills/shellport` into `~/.config/opencode/skills/`.

[Agent skill and API reference](skills/shellport/SKILL.md)
