# SLD 1.1.0

**Release date:** 2026-12-08

SLD is an open-source label designer and print workstation for Windows and
Linux. Version 1.1.0 adds a template library, new barcode symbologies, export
ranges, a headless Windows service and tray, CLI/API improvements and a single
Windows installer with a per-user/all-users choice.

- Source: <https://github.com/withcoresystem/SimpleLabelDesigner>
- License: GPL-3.0-or-later
- User manual: <https://github.com/withcoresystem/SimpleLabelDesigner/blob/main/docs/manual.md>
- Validation: <https://github.com/withcoresystem/SimpleLabelDesigner/blob/main/docs/validation.md>

## Downloads

| Platform | File | Size | SHA-256 |
|---|---|---:|---|
| Windows x64 | `SLD-1.1.0-win-x64-setup.exe` | 45,012,803 B | `b18d97d6778b2f2c310e1586b8f00dbef305e5fd3eab8dad46d792f826d2c96f` |
| Linux x86_64 | `SLD-1.1.0-linux-x64.AppImage` | 108,300,792 B | `8775f19620ad28cf5e48e16d4791214261f758d255f87736320c926e34740895` |

Direct download links:

- <https://github.com/withcoresystem/SimpleLabelDesigner/releases/download/v1.1.0/SLD-1.1.0-win-x64-setup.exe>
- <https://github.com/withcoresystem/SimpleLabelDesigner/releases/download/v1.1.0/SLD-1.1.0-linux-x64.AppImage>
- <https://github.com/withcoresystem/SimpleLabelDesigner/releases/download/v1.1.0/SHA256SUMS>

## Highlights

### Design and templates

- Template library with thumbnails, search, stable IDs and a configurable
  folder shared by the GUI, CLI and Windows service.
- Template metadata, tags and Document information improvements.
- Table editor: quick alignment, column/row sizing and Fit rows.
- Canvas Select/Hand tools; middle-button drag pans in any tool.
- Layer/group, undo/redo, autosave and crash recovery remain available.

### Barcodes

- New: UPC-E, GS1-128, GS1 DataBar and GS1 DataBar Limited.
- Code 39 is encoded without the optional checksum, so scanners return the
  exact data entered.
- Codabar normalises uppercase and adds missing A–D start/stop characters.
- GS1 DataBar validation uses the bound record value.
- Help documents common scanner settings such as check-digit transmission,
  UPC-E expansion, UPC-A as EAN-13 and symbology identifiers.

### Export

- Export **current record**, a **record range** (for example 1–10) or **all
  records**.
- PNG, SVG, JPEG and vector PDF output.
- Batch SVG/PNG/JPEG is saved as a ZIP whose default name includes the range and
  format, for example `shipping-label-4x6-all-svg.zip` or
  `shipping-label-4x6-1-10-svg.zip`.
- ZIP entries keep the original record numbers when exporting a range.

### CLI, API, service and tray

- CLI commands for print, export, validate, printers and templates.
- Custom printer profiles with multiple printers, media sizes and native
  ZPL/TSPL or raster fallback.
- HTTP API single/batch print with idempotency keys.
- Windows service `SLDService` for headless API/automation/SQL connectors.
- System tray companion with service status and start/stop controls.
- File-watch and SQL-poll automations with seen-row/watermark tracking.

## Windows installation

One installer handles both scopes. Setup starts without UAC (`asInvoker`).

- **Only me** (default) — installs under
  `%LOCALAPPDATA%\Programs\Simple Label Designer`, adds `bin` to the user PATH,
  creates a current-user tray Startup shortcut and does not install the Windows
  service. No administrator approval is required.
- **All users** — Windows asks for administrator approval only after this option
  is selected. Installs under `%ProgramFiles%\Simple Label Designer`, registers
  `SLDService`, creates `%PROGRAMDATA%\SLD\shared\templates`, adds `bin` to the
  machine PATH and creates an all-users tray Startup shortcut.

A restart is recommended on the finish page so the tray/service startup entries
take effect. Restart later is the default.

Uninstalling removes the application, service, shortcuts, PATH entry and `.sld`
association but keeps user templates and the database in `%APPDATA%\SLD`.

### Upgrading from 1.0.0

- The current-user install path is unchanged and can be upgraded directly.
- The 1.0.0 machine installer used
  `%ProgramFiles%\CORESYSTEM VN\Simple Label Designer`. The 1.1.0 machine
  install path is `%ProgramFiles%\Simple Label Designer`. Uninstall 1.0.0
  before installing 1.1.0 for all users.
- `%APPDATA%\SLD` and shared templates are preserved.
- If an existing machine installation is detected, choosing **Only me** is
  blocked so the installer cannot partially overwrite it.

### Signature status

- The 1.1.0 Windows installer is **unsigned**.
- Windows 11 Smart App Control may block unsigned builds; AppLocker/WDAC may
  also apply on managed devices.
- Verify the SHA-256 digest before running the installer.

## Linux

AppImage is built for x86_64 and bundles GTK3, WebKitGTK 4.0 and helper
processes. The host does not need WebKit development packages. glibc 2.34+ is
required.

```bash
chmod +x SLD-1.1.0-linux-x64.AppImage
./SLD-1.1.0-linux-x64.AppImage
```

If FUSE is unavailable:

```bash
./SLD-1.1.0-linux-x64.AppImage --appimage-extract-and-run
```

The AppImage uses XWayland by default because native Wayland can offset pointer
hits on the canvas. To test native Wayland:

```bash
SLD_USE_WAYLAND=1 ./SLD-1.1.0-linux-x64.AppImage
```

Example templates and data are bundled under `examples/` inside the AppImage and
are also available in the source tree at `src/examples/`.

## Validation summary

- Windows 11 x64: current-user and all-users install/uninstall, service, tray,
  API, SQL connector, restart and idempotency.
- Windows 10 22H2 x64: app startup, templates, preview, UI, SQL/TLS and print
  backend.
- Linux AppImage: Fedora, AlmaLinux 9.9/10.3, openSUSE Leap and Debian 13.
- 1000-label batch stress, throttled printer simulation, CSV/TSV/JSON/XLSX and
  SQLite/SQL Server data flows.
- Service remains stable under API load; no duplicate SQL prints after restart.

See `docs/validation.md` for details.

## Known limitations

- Physical 600 dpi printer calibration, media sensors and physical scanner
  testing for the newest symbologies still need real hardware.
- Windows 11 Smart App Control may block unsigned builds.
- SQL query results are capped at 1000 rows.
- macOS is out of scope.

## Verification

Linux:

```bash
sha256sum -c SHA256SUMS
```

Windows PowerShell:

```powershell
Get-FileHash .\SLD-1.1.0-win-x64-setup.exe -Algorithm SHA256
```

## License

SLD source code is licensed under **GPL-3.0-or-later**. Documentation and
examples/templates are CC BY 4.0; sample data is CC0; bundled fonts are SIL OFL
1.1. See `LICENSE`, `THIRD_PARTY_NOTICES.md` and `TRADEMARKS.md`.
