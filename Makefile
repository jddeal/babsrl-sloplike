.PHONY: all linux linux-deps windows web serve test run validate-content

all: linux windows web

linux windows web: validate-content

linux-deps:
	sh scripts/linux-deps.sh

# Use absolute paths because cgo compiles GLFW in the Go module cache.
ifneq ($(wildcard .deps/linux/usr/include/X11/Xlib.h),)
run linux: export CGO_CPPFLAGS += "-I$(CURDIR)/.deps/linux/usr/include"
run linux: export CGO_LDFLAGS += "-L$(CURDIR)/.deps/linux/lib"
endif

linux:
	mkdir -p dist/linux
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o dist/linux/stalkerl .

windows:
	mkdir -p dist/windows
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o dist/windows/stalkerl.exe .

web:
	mkdir -p dist/web
	GOOS=js GOARCH=wasm go build -buildvcs=false -trimpath -ldflags="-s -w" -o dist/web/stalkerl.wasm .
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/index.html dist/web/

serve: web
	python3 -m http.server 8080 --bind 127.0.0.1 --directory dist/web

test:
	go test ./internal/... ./content

run:
	go run -buildvcs=false . -content content

validate-content:
	go run -buildvcs=false ./cmd/validate-content
