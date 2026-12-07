# Builds the WebAssembly module into web/ together with the wasm_exec.js of
# the same Go version, which the module needs in order to run.
WASM_DIR := web

.PHONY: wasm
wasm:
	mkdir -p $(WASM_DIR)
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o $(WASM_DIR)/frilldora.wasm ./cmd/frilldora-wasm
	install -m 644 "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $(WASM_DIR)/  # GOROOT keeps it read-only; cp would copy that
