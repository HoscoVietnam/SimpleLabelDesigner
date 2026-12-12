# SLD — Simple Label Designer

**Open-source label design and printing for Windows and Linux.**

[English](README.md) · [Tiếng Việt](README.vi.md)

![SLD — fixed asset label editor with sample data](docs/screenshots/hero-fixed-asset.webp)

SLD is a free, local-first label designer and print workstation for factory,
warehouse, retail and office labels — from small desktop printers to industrial
Zebra/Honeywell-class devices.

It is built around one rule: **SLD does label design and printing well; data
comes from connectors.** Templates are portable JSON, printer profiles are
configurable, and the source is public.

## Repository layout

```text
.
├── README.md / README.vi.md
├── LICENSE / NOTICE / LICENSES
├── dist/                 release notes and checksums
├── docs/                 user manual, build guide, validation summary
├── docs/screenshots/     hero screenshot
└── src/                  Go, Wails, frontend, examples and build sources
```

The public repository contains source and user-facing documentation only.
Internal engineering specifications are kept in the private repository.

## Product model

- **SLD Desktop** — standalone Windows/Linux app. Local-first; no server needed.
- **[SLD-Network](https://github.com/withcoresystem/SLD-Network)** — optional
  all-in-one Linux server for central design, storage, connectors, RBAC and
  centralized print control.

Most users should start with SLD Desktop. SLD-Network is for organizations that
need multi-user governance and centralized operations.

## What's new in 1.2.0

- **Accent color profiles** — Teal, Ocean, Violet, Rose, Amber and Graphite in
  **Settings → Appearance**. The choice is stored per workstation.
- **Landscape by default** — new documents start at 150 × 100 mm, landscape.
  Existing templates keep their saved orientation.
- **Connector data formats** — prepare text, numbers, dates, booleans,
  concatenated fields and regex replacements before rows are bound to a label.
  Formats are stored with the connector and edited from the SQL connector
  panel.

SLD Desktop 1.2.0 is feature-complete. Future updates focus on serious
regressions, security and maintenance rather than new feature work.

## Features

### Design

- WYSIWYG designer with text, rich text, images, tables, shapes, lines,
  barcodes and QR codes.
- Six accent color profiles; light UI with theme-aware selection, rulers and
  canvas controls.
- 203/300/600 dpi output with Unicode/Vietnamese text, embedded Noto Sans,
  system fonts and CJK fallback.
- A4/A5/A6/A7/Letter, 4×6, 2×3…6×8 and custom label stock.
- Portrait/landscape, margins, columns/rows, gaps, page preview and multi-up
  print.
- Layers/groups, undo/redo, autosave and crash recovery.
- Select and Hand tools; middle-button pan; marquee and multi-select; 0.5 mm
  snapping, align, nudge, copy/paste, rotate and flip.
- Table editor with quick alignment, column/row sizing and Fit rows.
- Document metadata, validation warnings, code/lot generator and
  serial/date/time tokens.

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
- CSV/TSV/JSON/XLSX import; SQLite and SQL Server read-only queries with
  encrypted passwords and optional TLS.
- Connector data formats for text, numbers, dates, booleans, regex replacement
  and concatenated fields. Formatting runs before template binding; the seen-row
  filter and watermark still use the original row values.
- File-watch and SQL-poll automations with seen-row/watermark tracking.
- TCP 9100, Windows spooler, Linux USB and file test output.
- Batch print, print history, duplicate-label warning and best-effort
  cancellation.
- Custom printer profiles with multiple printers, media sizes, calibration and
  native ZPL/TSPL or raster fallback.
- Idempotent print jobs for safe ERP/CLI retries.

### Automation and integration

- Local Integration API, disabled by default, bearer-token protected.
- Single and batch print endpoints with idempotency keys.
- Headless `sld-cli` for production printing, export, validation, printer
  inspection and template management.
- Windows service `SLDService` plus tray status companion for all-users
  installations.

### Templates and export

- Template library with thumbnails, search, stable IDs and a configurable
  folder shared by GUI, CLI and Windows service.
- Template metadata, tags and document information.
- ZPL/EPL/TSPL import into editable objects.
- Export `.sld`, PNG, JPEG, SVG and vector PDF.
- Export the current record, a record range or all records.
- Multi-record PDF or ZIP of PNG/SVG/JPEG files; ZIP names include the range
  and format, for example `shipping-label-4x6-all-svg.zip` or
  `shipping-label-4x6-1-10-svg.zip`.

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
chmod +x SLD-1.2.0-linux-x64.AppImage
./SLD-1.2.0-linux-x64.AppImage
# If FUSE is unavailable:
./SLD-1.2.0-linux-x64.AppImage --appimage-extract-and-run
```

The AppImage bundles GTK3, WebKitGTK 4.0 and helper processes. The host does not
need WebKit development packages. glibc 2.34+ is required. XWayland is used by
default; set `SLD_USE_WAYLAND=1` to test native Wayland.

Release downloads include `SHA256SUMS`; verify the AppImage and Windows setup
before running them.

### First label

1. Open a template from `src/examples/` or create a blank label.
2. Open **Data → Import CSV / JSON / Excel** and choose a sample dataset.
3. Select a record and click **Use selected record**.
4. Adjust the layout and click **Print**.

See the [user manual](docs/manual.md) for the full workflow.

## Headless CLI

`sld-cli` uses the same template, dataset, render and print engine as the
desktop app:

```bash
sld-cli print \
  --template src/examples/shipping-label-4x6/shipping-label-4x6.sld \
  --data src/examples/shipping-label-4x6/shipping-orders.xlsx \
  --printer zebra-zpl-203 \
  --index 1
```

Use `--all` for every record, `--address` to override the printer address,
`--dry-run` to render without sending, `--idempotency-key` for safe ERP retries,
and `--log` for JSON-lines batch logs. The Windows installer adds `bin` to
`PATH`; the Linux build places the CLI next to the GUI binary.

```bash
sld-cli export \
  --template src/examples/shipping-label-4x6/shipping-label-4x6.sld \
  --data src/examples/shipping-label-4x6/shipping-orders.xlsx \
  --format svg --output label.svg --index 1
```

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
- [Release notes 1.2.0](dist/RELEASE_NOTES.md)
- [SLD-Network server](https://github.com/withcoresystem/SLD-Network)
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
- Physical printer calibration, media sensors and vendor-specific drivers still
  need testing on the actual printer.
- SQL query results are capped at 1000 rows.
- 1.2.0 is feature-complete; maintenance focuses on serious regressions.
- macOS is out of scope.
