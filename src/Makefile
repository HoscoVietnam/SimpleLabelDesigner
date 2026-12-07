.PHONY: tokens frontend check test build-linux build-windows build-installer-windows build-appimage build-cli build-cli-windows build-service-windows build-tray-windows clean

tokens:
	node scripts/build-tokens.mjs

frontend: tokens
	cd frontend && npm install --no-audit --no-fund && npm run build

check:
	cd frontend && npm run check

test:
	go test ./...

# Headless CLI.
build-cli:
	go build -trimpath -ldflags="-s -w" -o build/bin/sld-cli ./cmd/sld-cli

build-cli-windows:
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/bin/sld-cli.exe ./cmd/sld-cli

build-service-windows:
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/bin/sld-service.exe ./cmd/sld-service

build-tray-windows:
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/bin/sld-tray.exe ./cmd/sld-tray

# Linux build (needs gtk3/webkit2gtk dev packages, see docs/build.md)
build-linux: frontend
	wails build -clean

# Windows cross-build from Linux.
# Run build-linux first so Wails bindings exist, then this command.
build-windows: frontend build-cli-windows build-service-windows build-tray-windows
	wails build -platform windows/amd64 -skipbindings

# Single NSIS installer: asks CurrentUser/AllUsers at install time.
build-installer-windows: build-windows
	cd build/windows/installer && makensis \
	  -DARG_WAILS_AMD64_BINARY="$(CURDIR)/build/bin/sld.exe" \
	  -DARG_WAILS_CLI_BINARY="$(CURDIR)/build/bin/sld-cli.exe" \
	  -DARG_WAILS_SERVICE_BINARY="$(CURDIR)/build/bin/sld-service.exe" \
	  -DARG_WAILS_TRAY_BINARY="$(CURDIR)/build/bin/sld-tray.exe" \
	  project.nsi

build-appimage: build-linux
	bash scripts/build-appimage.sh

clean:
	rm -rf build/bin frontend/dist AppDir SLD.desktop sld.png sld-cli
