# SLD 1.2.0

**Release date:** 2026-12-12

SLD is an open-source label designer and print workstation for Windows and
Linux. Version 1.2.0 is a focused desktop update: accent color profiles,
landscape defaults for new documents, and connector data formats that prepare
rows before they are bound to a label.

- Source: <https://github.com/withcoresystem/SimpleLabelDesigner>
- SLD-Network server: <https://github.com/withcoresystem/SLD-Network>
- License: GPL-3.0-or-later
- User manual: <https://github.com/withcoresystem/SimpleLabelDesigner/blob/main/docs/manual.md>
- Validation: <https://github.com/withcoresystem/SimpleLabelDesigner/blob/main/docs/validation.md>

## Downloads

| Platform | File | Size | SHA-256 |
|---|---|---:|---|
| Windows x64 | `SLD-1.2.0-win-x64-setup.exe` | 44,845,431 B | `efed6747d0bfa68b64ed921de21ef6299f95b9d10c012b9252722ece966ef3e5` |
| Linux x86_64 | `SLD-1.2.0-linux-x64.AppImage` | 108,362,232 B | `58e9a649e0a836f1d537e4f79504e9fa4158c45c68caf0b5f576dd466b598a51` |

Direct download links:

- <https://github.com/withcoresystem/SimpleLabelDesigner/releases/download/v1.2.0/SLD-1.2.0-win-x64-setup.exe>
- <https://github.com/withcoresystem/SimpleLabelDesigner/releases/download/v1.2.0/SLD-1.2.0-linux-x64.AppImage>
- <https://github.com/withcoresystem/SimpleLabelDesigner/releases/download/v1.2.0/SHA256SUMS>

## Highlights

### Appearance

- Six accent color profiles: Teal, Ocean, Violet, Rose, Amber and Graphite.
- Choose the profile in **Settings → Appearance**. The setting is stored per
  workstation and needs no server or account.
- The accent updates controls, selection handles, ruler/marquee colors and
  data-field highlights.

### New document defaults

- New blank documents open at **150 × 100 mm, landscape**.
- Size presets keep the orientation you choose.
- Existing templates keep their saved orientation.
- Legacy documents without a saved layout get an orientation inferred from
  their width and height.

### Connector data formats

- Per-column formatting for connector rows, applied once before template
  binding.
- Types: **string**, **number**, **date**, **boolean**, **regex replacement**
  and **concat**.
- String: trim, upper/lower/title case, maximum length, prefix, suffix and
  default value.
- Number: 0–10 decimals, thousands separator, decimal separator, prefix and
  suffix.
- Date: ISO/RFC3339, date, datetime, Unix or custom input layout; output layout,
  timezone, prefix and suffix.
- Boolean: custom true/false labels.
- Regex: pattern and replacement.
- Concat: ordered source fields with a separator.
- Formats are validated before saving, stored in `connectors.formats_json`, and
  survive upgrades.
- Formatting runs on a copy of each row. The seen-row filter and SQL watermark
  continue to use the original values.
- Edit formats in the SQL connector panel: **Load columns**, then choose a
  column and type.

### Compatibility and maintenance

- Existing templates, printers, data sources, connectors, CLI scripts and API
  clients continue to work.
- The database migration adds an empty `formats_json` column to existing
  connectors.
- The print stack, `.sld` template format and Integration API contract are
  unchanged.
- SLD Desktop 1.2.0 is feature-complete. Future updates focus on serious
  regressions, security and maintenance rather than new feature work.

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

### Upgrading from 1.1.0

- Current-user and all-users install paths are unchanged; upgrade directly.
- `%APPDATA%\SLD` and shared templates are preserved.
- The `formats_json` migration runs automatically. Back up
  `%APPDATA%\SLD\sld.db` first if you run production connectors.
- Existing templates keep their orientation. New documents start landscape.
- Restart `SLDService` after upgrading an all-users installation.

### Signature status

- The 1.2.0 Windows installer is **unsigned**.
- Windows 11 Smart App Control may block unsigned builds; AppLocker/WDAC may
  also apply on managed devices.
- Verify the SHA-256 digest before running the installer.

## Linux

AppImage is built for x86_64 and bundles GTK3, WebKitGTK 4.0 and helper
processes. The host does not need WebKit development packages. glibc 2.34+ is
required.

```bash
chmod +x SLD-1.2.0-linux-x64.AppImage
./SLD-1.2.0-linux-x64.AppImage
```

If FUSE is unavailable:

```bash
./SLD-1.2.0-linux-x64.AppImage --appimage-extract-and-run
```

The AppImage uses XWayland by default because native Wayland can offset pointer
hits on the canvas. To test native Wayland:

```bash
SLD_USE_WAYLAND=1 ./SLD-1.2.0-linux-x64.AppImage
```

Example templates and data are bundled under `examples/` inside the AppImage and
are also available in the source tree at `src/examples/`.

## Validation summary

- Go tests, `go vet`, frontend `npm run check` and `npm run build` pass.
- Windows 11 x64: upgrade 1.1.0 → 1.2.0, uninstall and reinstall; GUI, tray,
  service, SQL Server connector, local API and headless print.
- Connector formats: string, number, date, boolean and concat verified in native
  ZPL output; raw-value seen-row and watermark behavior retained.
- Headless service: SQL query, formatting and print sink verified with a
  separate `%PROGRAMDATA%\SLD` database and vault.
- Integration API: health check, bearer-token enforcement, printer listing and
  `POST /api/v1/print` from a remote host.
- Linux: AppImage built and the Go/frontend test suites run on AlmaLinux 9.9.
  The 1.1.0 Linux matrix (Fedora, AlmaLinux, openSUSE and Debian) remains the
  compatibility baseline.
- The 1.1.0 regression coverage remains in the shared test suite: 1000-label
  batch printing, throttled printer simulation, CSV/TSV/JSON/XLSX and
  SQLite/SQL Server data flows.

See `docs/validation.md` for details.

## Known limitations

- Physical 600 dpi printer calibration, media sensors and physical scanner
  testing for the newest symbologies still need real hardware.
- Windows 11 Smart App Control may block unsigned builds.
- SQL query results are capped at 1000 rows.
- Connector formats are evaluated per row in memory; very wide result sets are
  still limited by the query cap.
- macOS is out of scope.

## Verification

Linux:

```bash
sha256sum -c SHA256SUMS
```

Windows PowerShell:

```powershell
Get-FileHash .\SLD-1.2.0-win-x64-setup.exe -Algorithm SHA256
```

## License

SLD source code is licensed under **GPL-3.0-or-later**. Documentation and
examples/templates are CC BY 4.0; sample data is CC0; bundled fonts are SIL OFL
1.1. See `LICENSE`, `THIRD_PARTY_NOTICES.md` and `TRADEMARKS.md`.
