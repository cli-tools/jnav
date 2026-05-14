VERSION ?= dev
PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin
MANDIR ?= $(PREFIX)/share/man
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build test lint man install clean

build:
	go build -trimpath -ldflags="$(LDFLAGS)" -o bin/jnav ./cmd/jnav

test:
	go test ./...

lint:
	@test -z "$$(gofmt -s -l .)" || (echo "Formatting issues found:"; gofmt -s -l .; exit 1)
	go vet ./...

man:
	mandoc -Tlint man/jnav.1

install: build
	install -d "$(DESTDIR)$(BINDIR)"
	install -m 0755 bin/jnav "$(DESTDIR)$(BINDIR)/jnav"
	install -d "$(DESTDIR)$(MANDIR)/man1"
	install -m 0644 man/jnav.1 "$(DESTDIR)$(MANDIR)/man1/jnav.1"

clean:
	rm -rf bin dist coverage.out
