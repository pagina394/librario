# SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
#
# SPDX-License-Identifier: AGPL-3.0-only

.SUFFIXES:

PKGNAME := librario
PKGBIN  := $(PKGNAME)ctl

PREFIX     := /usr/local
BINDIR     := bin
SHAREDIR   := share
MANDIR     := ${SHAREDIR}/man
PKGDIR     := ./cmd/librarioctl/
CONFIGDIR  := config
DOCDIR     := docs
OUTDIR     := build

GO        ?= go
GIT       ?= git
REUSE     ?= reuse
RM        ?= rm
INSTALL   ?= install
SCDOC     ?= scdoc
SQUAWK    ?= squawk
SQLFLUFF  ?= sqlfluff

CGO_ENABLED   := 1
CGO_CFLAGS    := -O3 \
				 -fstack-protector-strong \
				 -fPIE \
				 -D_FORTIFY_SOURCE=2
ifeq ($(shell uname -s),Linux)
    CGO_LDFLAGS := -Wl,-z,relro \
                   -Wl,-z,now \
                   -Wl,-z,noexecstack
else ifeq ($(shell uname -s),Darwin)
    CGO_LDFLAGS := -Wl,-bind_at_load \
                   -Wl,-dead_strip
endif
GOBUILD_FLAGS := -trimpath \
				 -buildmode=pie \
				 -mod=readonly \
				 -modcacherw
LDFLAGS       := -s -w -linkmode=external
GOBUILD_OUT   := -o $(OUTDIR)/$(PKGBIN)
GOBUILD_OPTS  := $(GOBUILD_FLAGS) -ldflags '$(LDFLAGS)' $(GOBUILD_OUT)

export CGO_ENABLED
export CGO_CFLAGS
export CGO_LDFLAGS

all: build build/doc

pre-commit: tidy fmt lint test/unit test/security build clean # Runs all pre-commit checks.

commit: pre-commit # Commits the changes to the repository.
	$(GIT) commit -s

generate/sql: # Generates the type-safe SQL code for Go.
	$(GO) run 'github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0' generate \
		--file 'internal/database/gendb/config/sqlc.json'

generate/graphql: # Generates the GraphQL client code for the Hardcover extractor.
	cd 'internal/source/extractors/hardcover/gengraphql'
	$(GO) run 'github.com/Khan/genqlient@latest'
	cd '../../../../../'

build: # Builds an application binary.
	$(GO) build $(GOBUILD_OPTS) $(PKGDIR)

build/doc: # Builds the manpages.
	$(SCDOC) <$(DOCDIR)/$(PKGNAME).1.scd >$(OUTDIR)/$(PKGNAME).1
	$(SCDOC) <$(DOCDIR)/$(PKGNAME).5.scd >$(OUTDIR)/$(PKGNAME).5

install: # Installs the release binary and other assets.
	$(INSTALL) -d \
		$(DESTDIR)$(PREFIX)/$(BINDIR)/ \
        $(DESTDIR)$(PREFIX)/$(SHAREDIR)/$(PKGNAME)/ \
        $(DESTDIR)$(PREFIX)/$(SHAREDIR)/$(PKGNAME)/apparmor/ \
        $(DESTDIR)$(PREFIX)/$(SHAREDIR)/$(PKGNAME)/nginx/ \
        $(DESTDIR)$(PREFIX)/$(SHAREDIR)/$(PKGNAME)/systemd/ \
        $(DESTDIR)$(PREFIX)/$(MANDIR)/man1/ \
        $(DESTDIR)$(PREFIX)/$(MANDIR)/man5/
	$(INSTALL) -pm 0755 $(OUTDIR)/$(PKGBIN) \
        $(DESTDIR)$(PREFIX)/$(BINDIR)/
	$(INSTALL) -pm 0644 $(CONFIGDIR)/config.example.json \
		$(DESTDIR)$(PREFIX)/$(SHAREDIR)/$(PKGNAME)/
	$(INSTALL) -pm 0644 $(CONFIGDIR)/apparmor/usr.local.bin.$(PKGBIN) \
		$(DESTDIR)$(PREFIX)/$(SHAREDIR)/$(PKGNAME)/apparmor/
	$(INSTALL) -pm 0644 $(CONFIGDIR)/nginx/api.example.com \
		$(DESTDIR)$(PREFIX)/$(SHAREDIR)/$(PKGNAME)/nginx/
	$(INSTALL) -pm 0644 $(CONFIGDIR)/systemd/$(PKGNAME).service \
		$(DESTDIR)$(PREFIX)/$(SHAREDIR)/$(PKGNAME)/systemd/
	$(INSTALL) -pm 0644 $(OUTDIR)/$(PKGNAME).1 \
		$(DESTDIR)$(PREFIX)/$(MANDIR)/man1/
	$(INSTALL) -pm 0644 $(OUTDIR)/$(PKGNAME).5 \
		$(DESTDIR)$(PREFIX)/$(MANDIR)/man5/

uninstall: # Uninstall binary and assets.
	$(RM) -f $(DESTDIR)$(PREFIX)/$(BINDIR)/$(PKGBIN)
	$(RM) -rf $(DESTDIR)$(PREFIX)/$(SHAREDIR)/$(PKGNAME)
	$(RM) -f $(DESTDIR)$(PREFIX)/$(MANDIR)/man1/$(PKGNAME).1
	$(RM) -f $(DESTDIR)$(PREFIX)/$(MANDIR)/man5/$(PKGNAME).5

development: # Starts the server for development.
	LIBRARIO_ENVIRONMENT='development' CREDENTIALS_DIRECTORY='.dev' \
						 $(GO) run ${PKGDIR} start \
						 --config '.dev/config.json' || exit 0

tidy: # Updates the go.mod file to ensure it matches the source code.
	$(GO) mod tidy

fmt: # Formats Go source files in this repository.
	$(GO) run 'github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest' fmt ./...

lint: lint/go lint/sql # Lint the codebase using various tools.

lint/go: # Runs golangci-lint on Go files.
	$(GO) run 'github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest' run ./...

lint/sql: # Runs squawk and sqlfluff on SQL files.
	$(SQUAWK) --exclude='require-concurrent-index-creation' \
		"internal/database/migrations/*.up.sql"
	$(SQLFLUFF) lint --dialect 'postgres' --templater 'raw' \
		--library-path 'none' 'internal/database/migrations'
	$(SQLFLUFF) lint --dialect 'postgres' --templater 'raw' \
		--library-path 'none' 'internal/database/gendb/config/query.sql'

lint/licenses: # Run reuse to ensure the project complies with the REUSE specification.
	$(REUSE) lint --lines

test: test/unit test/integration test/security # Runs all tests.

test/unit: # Runs unit tests.
	$(GO) test -cover -race -vet all -mod readonly -short ./...

test/unit/coverage: # Runs unit tests with coverage information.
	$(GO) test -cover -coverprofile cover.out -race -vet all -mod readonly -short ./...
	$(GO) tool cover -html=cover.out

test/integration: # Runs integration tests.
	$(GO) test -cover -race -vet all -mod readonly ./...

test/security: # Analyzes the codebase and looks for vulnerabilities affecting it.
	$(GO) run 'golang.org/x/vuln/cmd/govulncheck@latest' ./...

licenses: # Runs go-licenses to check the licenses of the dependencies and generate a CSV file.
	$(GO) run 'github.com/google/go-licenses@latest' report \
		--template '.assets/license-3rdparty.tpl' \
		--ignore 'go.pagina394.com/librario' \
		'go.pagina394.com/librario/cmd/librarioctl' > 'LICENSE-3rdparty.csv'

clean: # Cleans cache files from tests and deletes any build output.
	$(RM) -rf $(OUTDIR) cover.out

.PHONY: all pre-commit commit generate/sql generate/graphql build \
	build/doc install uninstall development tidy fmt lint lint/go \
	lint/sql lint/licenses test test/unit test/unit/coverage \
	test/integration test/security licenses clean
