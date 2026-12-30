PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin

.PHONY: build init start install uninstall test-e2e demos

install: build
	sudo install -Dm755 bin/gitport/main $(BINDIR)/gitport
	sudo setcap 'cap_net_bind_service=+ep' $(BINDIR)/gitport

build:
	go build -o bin/gitport/main cmd/gitport/main.go

init:
	sudo ./bin/gitport/main init

start:
	sudo ./bin/gitport/main start

uninstall:
	sudo rm -f $(BINDIR)/gitport

# End-to-end test: two containers on a private network clone, push, pull and
# open the ssh dashboard. Needs Docker or Podman (GITPORT_E2E_ENGINE=podman).
test-e2e:
	go test -tags e2e -v -count=1 ./test/e2e/

# Re-record the README GIFs in img/ from the tapes in demo/. Needs vhs, ffmpeg
# and tmux.
demos:
	demo/record.sh demo/init.tape img/gitport_init_demo.gif
	demo/record.sh demo/start.tape img/gitport_start_demo.gif
	demo/record.sh demo/dashboard.tape img/gitport_ssh_demo.gif
