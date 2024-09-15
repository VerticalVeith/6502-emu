.PHONY: all
all: build-wasm build-server

.PHONY: build-wasm
build-wasm:
	GOARCH=wasm GOOS=js go build -o bin/static/lib.wasm cmd/wasm/main.go

.PHONY: build-server
build-server:
	go build -o bin/server.exe cmd/web/main.go
	cd web
	yarn
	yarn build
	cp -r web/dist/ bin/

.PHONY: webdev
webdev: build-wasm
	cp bin/static/lib.wasm web/public/

.PHONY: clean
clean:
	rm -f web/public/lib.wasm
	rm -f -R web/dist
	rm -f -R bin
