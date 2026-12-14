VERSION ?= 0.1.0
FLAGS := -trimpath -ldflags '-X main.version=$(VERSION)'
ARCHES := amd64 arm64
BINARIES := $(foreach arch,$(ARCHES),shellport-linux-$(arch) shellport-darwin-$(arch) shellport-windows-$(arch).exe)
PACKAGES := $(foreach arch,$(ARCHES),shellport_$(VERSION)_$(arch).deb)

.PHONY: build run test install clean release build-all deb checksums $(BINARIES) $(PACKAGES)

build:
	go build $(FLAGS) -o shellport .

run: build
	./shellport

test:
	go test -race ./...

install:
	go install $(FLAGS) .

dist:
	mkdir -p dist

build-all: $(BINARIES)

$(BINARIES): | dist
	CGO_ENABLED=0 GOOS=$(word 2,$(subst -, ,$@)) GOARCH=$(lastword $(subst -, ,$(basename $@))) go build $(FLAGS) -o dist/$@ .

deb: $(PACKAGES)

$(PACKAGES): shellport_$(VERSION)_%.deb: shellport-linux-%
	@set -eu; \
	root=$$(mktemp -d); \
	trap 'rm -rf "$$root"' EXIT; \
	install -d -m 755 "$$root/DEBIAN"; \
	chmod 755 "$$root"; \
	install -Dm755 dist/$< "$$root/usr/bin/shellport"; \
	printf '%s\n' 'Package: shellport' 'Version: $(VERSION)' 'Architecture: $*' \
		'Maintainer: user0608 <user0608@users.noreply.github.com>' \
		'Description: ShellPort development build' > "$$root/DEBIAN/control"; \
	dpkg-deb --root-owner-group --build "$$root" dist/$@

checksums: build-all deb
	cd dist && sha256sum $(BINARIES) $(PACKAGES) > checksums.txt

release: test checksums

clean:
	rm -rf dist shellport
