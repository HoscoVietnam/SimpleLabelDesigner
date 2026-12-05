# SLD 1.0.0

**Release date:** 2026-12-05

SLD is an open-source label designer and print workstation for Windows and
Linux. This release provides the first public Windows installers and Linux
AppImage.

- Source: <https://github.com/withcoresystem/SimpleLabelDesigner>
- License: GPL-3.0-or-later
- User manual: <https://github.com/withcoresystem/SimpleLabelDesigner/blob/main/docs/manual.md>
- Validation: <https://github.com/withcoresystem/SimpleLabelDesigner/blob/main/docs/validation.md>

## Downloads

| Platform | File | Size | SHA-256 |
|---|---|---:|---|
| Windows x64, per-user | `SLD-1.0.0-win-x64-user-setup.exe` | 20,772,752 B | `1a7b491ef00a8790ffc6190477755023f5320bfb2624ca7c6f9b7eb6805c2a56` |
| Windows x64, machine | `SLD-1.0.0-win-x64-machine-setup.exe` | 20,764,670 B | `b6ae4ba7693b5c841d345a46c6f518fbc5fc782e7f6e6cfcd14c38a520d45668` |
| Linux x86_64 | `SLD-x86_64.AppImage` | 105,576,952 B | `2dbaf5f31951429f3f4e998b3d683e62562e85f853ad7f80a880a1864058a8b4` |

Direct download links:

- <https://github.com/withcoresystem/SimpleLabelDesigner/releases/download/v1.0.0/SLD-1.0.0-win-x64-user-setup.exe>
- <https://github.com/withcoresystem/SimpleLabelDesigner/releases/download/v1.0.0/SLD-1.0.0-win-x64-machine-setup.exe>
- <https://github.com/withcoresystem/SimpleLabelDesigner/releases/download/v1.0.0/SLD-x86_64.AppImage>
- <https://github.com/withcoresystem/SimpleLabelDesigner/releases/download/v1.0.0/SHA256SUMS>

## Windows

Requirements:

- Windows 10 22H2 x64 or Windows 11 x64
- Microsoft Edge WebView2 Runtime; the installer installs it if missing
- Windows 10 S Mode, 32-bit Windows and native ARM64 are not supported

Choose one installer:

- **`user`** — per-user install, no administrator rights required.
  Installs to `%LOCALAPPDATA%\Programs\Simple Label Designer` and registers
  shortcuts plus the `.sld` association for the current user. Recommended for
  normal desktop use.
- **`machine`** — all-users install, requires administrator/UAC.
  Installs to `%ProgramFiles%\CORESYSTEM VN\Simple Label Designer` and creates
  all-users shortcuts and the `.sld` association.

Both installers are silent-capable (`/S`) and can be removed through
**Settings → Apps → Installed apps**.

Uninstalling removes the application, shortcuts and `.sld` association but keeps
user templates and the local database in `%APPDATA%\SLD`.

### Signature status

- The per-user installer carries a **self-signed Authenticode test signature**
  for `CN=CORESYSTEM VN`. It is **not publicly trusted**; Windows reports an
  unknown publisher until the test root CA is deployed.
- The machine installer is **unsigned**.
- A public OV code-signing certificate is not available for this release.
  Verify the SHA-256 digest above before running either installer.

## Linux

The AppImage is built for x86_64 and bundles GTK3, WebKitGTK 4.0 and helper
processes. The host does not need WebKit development packages. glibc 2.34+ is
required.

```bash
chmod +x SLD-x86_64.AppImage
./SLD-x86_64.AppImage
```

If FUSE is unavailable:

```bash
./SLD-x86_64.AppImage --appimage-extract-and-run
```

The AppImage uses XWayland by default because native Wayland can offset pointer
hits on the canvas. To test native Wayland:

```bash
SLD_USE_WAYLAND=1 ./SLD-x86_64.AppImage
```

Example templates and data are bundled under `examples/` inside the AppImage and
are also available in the source tree at `src/examples/`.

## What is included

- WYSIWYG label designer with objects, rich text, images, tables, shapes, lines,
  barcodes and QR codes.
- 203/300 dpi output, Unicode and Vietnamese text, embedded Noto Sans plus
  system fonts.
- A4/A5/A6/A7/Letter, 4×6, 2×3…6×8 and custom label stock.
- Data binding with `{{field}}` in text, rich text, barcodes and table cells.
- CSV/TSV/JSON/XLSX import; read-only SQLite and SQL Server queries.
- TCP 9100, Windows spooler, Linux USB and file test output.
- Batch printing, print history, duplicate-label warning and cancellation.
- File-watch and SQL-poll automations.
- Local Integration API, disabled by default, bearer-token protected.
- ZPL/EPL/TSPL import and `.sld`, PNG, JPEG, PDF export.

## Validation

- Windows 10 22H2 x64 and Windows 11 x64: app startup, templates, preview, UI,
  data import, SQL/TLS and print backend.
- Per-user installer: install and uninstall exit code 0, shortcuts and `.sld`
  association created and removed, `%APPDATA%\SLD` preserved.
- Machine installer: tested on Windows 10 22H2 x64 on 2026-12-05. Install and
  uninstall exit code 0, `%ProgramFiles%` install, all-users shortcuts, HKLM
  uninstall entry and `.sld` association created and removed, `%APPDATA%\SLD`
  preserved.
- Linux AppImage: Fedora, AlmaLinux 9.9/10.3, openSUSE Leap and Debian 13.
- 1000-label batch stress, throttled printer simulation, CSV/TSV/JSON/XLSX and
  SQLite/SQL Server data flows.

See `docs/validation.md` for details.

## Known limitations

- The Windows print dialog UI path and physical printer calibration/media
  sensors still need testing on real hardware.
- Windows 11 Smart App Control may block unsigned builds; AppLocker/WDAC may
  apply on managed devices.
- Self-signed signing is for testing/domain trust only and is not a substitute
  for a publicly trusted certificate.
- SQL query results are capped at 1000 rows.
- macOS is out of scope.

## Verification

Linux:

```bash
sha256sum -c SHA256SUMS
```

Windows PowerShell:

```powershell
Get-FileHash .\SLD-1.0.0-win-x64-user-setup.exe -Algorithm SHA256
Get-FileHash .\SLD-1.0.0-win-x64-machine-setup.exe -Algorithm SHA256
```

## License

SLD source code is licensed under **GPL-3.0-or-later**. Documentation and
examples/templates are CC BY 4.0; sample data is CC0; bundled fonts are SIL OFL
1.1. See `LICENSE`, `THIRD_PARTY_NOTICES.md` and `TRADEMARKS.md`.
