.PHONY: build install check test
bindir = $(HOME)/.local/bin
rexdir = $(or $(XDG_CONFIG_HOME),$(HOME)/.config)/rex

build:
	CGO_ENABLED=0 go build -o bin/ .

install: build
	mkdir -p "$(bindir)" "$(rexdir)"
	install -m 755 bin/rex-scout "$(bindir)/rex-scout"
	install -m 644 rexscout.lua "$(rexdir)/rexscout.lua"

check: build
	gofmt -l . | (! grep .)
	go vet ./...
	go test ./...

# test/run.sh needs the rex and jq commands, and starts isolated Rex servers.
test: check
	test/run.sh
