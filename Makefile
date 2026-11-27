VERSION := v0.10.0
GO_BUILD := CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"

.PHONY: build web server check clean

build: web server

web:
	test -d web/node_modules || (cd web && npm install --no-audit --no-fund)
	cd web && npm run build

server:
	$(GO_BUILD) -o bin/formledger ./cmd/formledger

check:
	gofmt -l . | (! grep .)
	go vet ./...
	cd web && npm run check

clean:
	rm -rf bin web/dist/assets web/dist/index.html
