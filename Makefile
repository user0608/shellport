VERSION ?= 0.1.0
FLAGS := -trimpath -ldflags '-X main.version=$(VERSION)'
LINUX := shellport-linux-amd64
WINDOWS := shellport-windows-amd64.exe
PACKAGE := shellport_$(VERSION)_amd64.deb

.PHONY: build run test coverage install clean release publish build-all linux windows deb checksums

build:
	go build $(FLAGS) -o shellport .

run: build
	./shellport

test:
	go test -race ./...

coverage:
	go test -cover ./...

install:
	go install $(FLAGS) .

dist:
	mkdir -p dist

build-all: linux windows

linux: | dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(FLAGS) -o dist/$(LINUX) .

windows: | dist
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build $(FLAGS) -o dist/$(WINDOWS) .

deb: linux
	@set -eu; \
	root=$$(mktemp -d); \
	trap 'rm -rf "$$root"' EXIT; \
	install -d -m 755 "$$root/DEBIAN"; \
	chmod 755 "$$root"; \
	install -Dm755 dist/$(LINUX) "$$root/usr/bin/shellport"; \
	printf '%s\n' 'Package: shellport' 'Version: $(VERSION)' 'Architecture: amd64' \
		'Maintainer: user0608 <user0608@users.noreply.github.com>' \
		'Description: Temporary HTTP sessions and file uploads' > "$$root/DEBIAN/control"; \
	dpkg-deb --root-owner-group --build "$$root" dist/$(PACKAGE)

checksums: build-all deb
	cd dist && sha256sum $(LINUX) $(WINDOWS) $(PACKAGE) > checksums.txt

release: test
	$(MAKE) checksums

publish:
	@test "$(origin VERSION)" = 'command line' && printf '%s\n' "$$VERSION" | grep -Eq '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$$' || \
		{ echo 'Usage: make publish VERSION=X.Y.Z' >&2; exit 1; }
	@test -z "$$(git status --porcelain)" || { echo 'Commit changes before publishing.' >&2; exit 1; }
	@git fetch --no-tags origin refs/heads/master
	@test "$$(git rev-parse HEAD)" = "$$(git rev-parse FETCH_HEAD)" || \
		{ echo 'Publish from the current origin/master commit.' >&2; exit 1; }
	@tag=$$(git ls-remote --refs origin "refs/tags/v$$VERSION") || exit 1; \
		test -z "$$tag" || { echo "Tag v$$VERSION already exists on origin." >&2; exit 1; }
	git push origin "HEAD:refs/tags/v$$VERSION"

clean:
	rm -rf dist shellport
