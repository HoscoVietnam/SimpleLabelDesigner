# SLD — Simple Label Designer

**Open-source label design and printing for Windows and Linux.**

[English](README.md) · [Tiếng Việt](README.vi.md)

![SLD — fixed asset label editor with sample data](docs/screenshots/hero-fixed-asset.webp)

SLD is a free, local-first label designer and print workstation for factory,
warehouse, retail and office labels — from small desktop printers to industrial
Zebra/Honeywell-class devices.

## Repository layout

```text
.
├── README.md / README.vi.md
├── LICENSE / NOTICE / LICENSES
├── dist/                 release notes and checksums
├── docs/                 user manual, build guide, validation summary
├── docs/screenshots/     hero screenshot
└── src/                  Go, Wails, frontend and build sources
```

The public repository contains source and user-facing documentation only.
Internal engineering specifications are kept in the private repository.

## What's new in 1.1.0

- Template library with thumbnails, search, stable IDs and a configurable
  folder shared by the GUI, CLI and Windows service.
- New 1D symbologies: UPC-E, GS1-128, GS1 DataBar and GS1 DataBar Limited.
- Export by **current record**, **record range** (for example 1–10) or **all
  records**; batch ZIP names include the range and format.
- Headless Windows service and system tray companion.
- CLI commands for print, export, validate, printers and templates.
- Custom printer profiles with native ZPL/TSPL or raster fallback.
- Table editor improvements, canvas Select/Hand tools and middle-button pan.
- One Windows installer that asks for per-user or all-users installation and
  requests administrator approval only for all users.
- Code 39 no longer adds the optional checksum, so scanner data matches the
  entered value.

## Product model

- **SLD** — standalone desktop app for Windows and Linux, local-first.
- **SLD-Network** — optional all-in-one Linux server for central design,
  storage, connectors, RBAC and centralized print control.

## Features

### Design

- WYSIWYG designer with text, rich text, images, tables, shapes, lines,
  barcodes and QR codes.
- 203/300/600 dpi output with Unicode/Vietnamese text, Noto Sans and system
  fonts.
- A4/A5/A6/A7/Letter, 4×6, 2×3…6×8 and custom label stock.
- Portrait/landscape, margins, columns/rows, gaps, page preview and multi-up
  print.
- Layers/groups, undo/redo, autosave and crash recovery.
- Select and Hand tools; middle-button drag pans in any tool.
- Table editor with quick alignment, column/row sizing and Fit rows.

### Barcodes

- Code 128, GS1-128, Code 39, Code 93, EAN-13, EAN-8, UPC-A, UPC-E, ITF,
  ITF-14, Codabar, GS1 DataBar and GS1 DataBar Limited.
- QR Code, Data Matrix, PDF417 and Aztec.
- Scanner-friendly output: Code 39 has no optional checksum, Codabar adds
  missing A–D start/stop characters, and UPC-E remains a compact UPC-E symbol.
- Help includes scanner settings for check digits, UPC-E expansion and
  symbology identifiers.

### Data and printing

- Data binding with `{{field}}` in text, rich text, barcodes and table cells.
- CSV/TSV/JSON/XLSX import; SQLite and SQL Server read-only queries.
- TCP 9100, Windows spooler, Linux USB and file test output.
- Batch print, print history, duplicate-label warning and best-effort
  cancellation.
- Custom printer profiles with multiple printers and media sizes.
- Protocols: native ZPL, native TSPL and raster fallback.

### Automation and integration

- File-watch and SQL-poll automations with seen-row/watermark tracking.
- Local Integration API, disabled by default, bearer-token protected.
- Print and batch endpoints with idempotency keys.
- Headless CLI for production printing, export and validation.
- Windows service `SLDService` plus tray status companion.

### Templates and export

- Template metadata, tags, stable IDs and a searchable template library.
- ZPL/EPL/TSPL import into editable objects.
- Export `.sld`, PNG, JPEG, SVG and vector PDF.
- Multi-record PDF or ZIP of PNG/SVG/JPEG files.
- Default ZIP names avoid collisions, for example
  `shipping-label-4x6-all-svg.zip` or `shipping-label-4x6-1-10-svg.zip`.

## Quick start

### Windows

Download the installer from
[GitHub Releases](https://github.com/withcoresystem/SimpleLabelDesigner/releases).
One installer supports both installation scopes:

- **Only me** (default) — `%LOCALAPPDATA%\Programs\Simple Label Designer`.
  No administrator approval. GUI, CLI and tray start with the current user;
  there is no Windows service.
- **All users** — `%ProgramFiles%\Simple Label Designer`. Windows asks for
  administrator approval only after you choose this option. Installs the
  `SLDService` service, shared templates and tray startup for all users.

A restart is recommended on the finish page so the tray and service startup
entries take effect. Windows 10 22H2 x64 and Windows 11 x64 are tested;
WebView2 Runtime is required and handled by the installer.

### Linux

```bash
chmod +x SLD-1.1.0-linux-x64.AppImage
./SLD-1.1.0-linux-x64.AppImage
# If FUSE is unavailable:
./SLD-1.1.0-linux-x64.AppImage --appimage-extract-and-run
```

The AppImage bundles GTK3, WebKitGTK 4.0 and helper processes. The host does not
need WebKit development packages. glibc 2.34+ is required.

### First label

1. Open a template from `src/examples/` or create a blank label.
2. Open **Data → Import CSV / JSON / Excel** and choose a sample dataset.
3. Select a record and click **Use selected record**.
4. Adjust the layout and click **Print**.

See the [user manual](docs/manual.md) for the full workflow.

## Example templates

All examples are under `src/examples/`:

| Example | Size | Data | Records |
|---|---|---|---:|
| IT asset A7 / CMDB | 74 × 105 mm | SQLite / JSON | 4 |
| Fixed asset tag | 152.4 × 101.6 mm, 4×6 landscape | CSV | 50 |
| Shipping label | 101.6 × 152.4 mm, 4×6 portrait | XLSX | 20 |
| Product label | 101.6 × 152.4 mm, 4×6 portrait | JSON | 10 |

## Build and test

Requirements: Go 1.26+, Node.js 22+, Wails v2.17.x, NSIS for the Windows
installer, and Linux GTK3/WebKitGTK development packages for the Linux build.

```bash
cd src

node scripts/build-tokens.mjs
cd frontend && npm ci && cd ..

# First build generates frontend/wailsjs and frontend/dist.
wails build -clean

cd frontend && npm run check && cd ..
go test ./...
go vet ./...
```

Windows cross-build and the single installer:

```bash
cd src
make build-installer-windows
```

Linux AppImage:

```bash
cd src
make build-appimage
```

See [docs/build.md](docs/build.md) for details and output paths.

## Documentation

- [User manual](docs/manual.md)
- [Build & test](docs/build.md)
- [Validation summary](docs/validation.md)
- [Release notes 1.1.0](dist/RELEASE_NOTES.md)
- [License](LICENSE)
- [Third-party notices](THIRD_PARTY_NOTICES.md)
- [Trademark policy](TRADEMARKS.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)

## License

Code is licensed under **GPL-3.0-or-later**. Documentation is CC BY 4.0;
examples/templates are CC BY 4.0; sample data is CC0; fonts are under SIL OFL
1.1.

There is no CLA, no dual licensing, no open-core feature gate and no
proprietary code in this repository.

## Status and limitations

- Windows 11 and Windows 10 22H2 x64 are tested.
- Linux AppImage is tested on Fedora, AlmaLinux, openSUSE and Debian.
- Windows unsigned builds may be blocked by Smart App Control on Windows 11;
  Windows 10 has no SAC but SmartScreen/AppLocker/WDAC may apply.
- Physical 600 dpi printer calibration, media sensors and physical scanner
  testing for the newest symbologies still need real hardware.
- macOS is out of scope.
