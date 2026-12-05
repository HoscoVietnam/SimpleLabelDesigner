.PHONY: tokens frontend check test build-linux build-windows clean

tokens:
	node scripts/build-tokens.mjs

frontend: tokens
	cd frontend && npm install --no-audit --no-fund && npm run build

check:
	cd frontend && npm run check

test:
	go test ./...

# Linux build (needs gtk3/webkit2gtk dev packages, see docs/build.md)
build-linux: frontend
	wails build -clean

# Windows cross-build from Linux.
# Run build-linux first so Wails bindings exist, then this command.
build-windows: frontend
	wails build -platform windows/amd64 -skipbindings

clean:
	rm -rf build/bin frontend/dist AppDir SLD.desktop sld.png
