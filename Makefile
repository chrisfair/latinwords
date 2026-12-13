PREFIX ?= /usr
BINDIR ?= $(PREFIX)/bin

.DEFAULT_GOAL := check
.PHONY: fmt vet test coverage build-frontend build-cli build-gui check install clean

fmt:
	gofmt -s -w .

build-frontend:
	cd frontend && npm install && npm run build

vet: build-frontend
	go vet ./...

test:
	go test -race ./internal/...

coverage:
	go test -race -coverprofile=coverage.out ./internal/...
	go tool cover -func=coverage.out
	@TOTAL=$$(go tool cover -func=coverage.out | awk '/^total:/ {gsub("%","",$$3); print $$3}'); \
	echo "Total coverage: $${TOTAL}%"; \
	awk -v t="$$TOTAL" 'BEGIN { if (t+0 < 95.0) { print "FAIL: coverage " t "% is below 95%"; exit 1 } else { print "PASS: coverage " t "% >= 95%" } }'

build-cli:
	mkdir -p bin
	go build -o bin/latinwords ./cmd/latinwords

build-gui: build-frontend
	mkdir -p build/bin
	go build -tags "desktop,production,webkit2_41" -o build/bin/latinwords-gui .

check: vet coverage build-cli build-gui

install: build-cli build-gui
	install -Dm755 bin/latinwords "$(DESTDIR)$(BINDIR)/latinwords"
	install -Dm755 build/bin/latinwords-gui "$(DESTDIR)$(BINDIR)/latinwords-gui"
	install -Dm644 packaging/latinwords.1 "$(DESTDIR)$(PREFIX)/share/man/man1/latinwords.1"
	install -Dm644 packaging/latinwords.desktop "$(DESTDIR)$(PREFIX)/share/applications/latinwords.desktop"
	install -Dm644 LICENSE "$(DESTDIR)$(PREFIX)/share/licenses/latinwords/LICENSE"

clean:
	rm -rf bin build/bin coverage.out frontend/dist
