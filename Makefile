build:
	env GOARCH=wasm GOOS=js echo "hi"

run:
	go run cmd/wasm/main.go