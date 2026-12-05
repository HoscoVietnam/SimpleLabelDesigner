# SLD — User manual

This manual covers the standalone desktop app. For architecture, connector and
build details, see the other documents linked from the README.

## 1. Supported platforms

- Windows 10 22H2 x64
- Windows 11 x64
- Linux x86_64 (AppImage)
- Windows 10/11 requires Microsoft Edge WebView2 Runtime
- Windows 10 S Mode, 32-bit Windows and native ARM64 are not supported
- macOS is out of scope

## 2. Install and launch

### Windows

Download the Windows installer or ZIP from GitHub Releases.

The per-user installer installs under:

```text
%LOCALAPPDATA%\Programs\Simple Label Designer
```

It creates Start Menu and Desktop shortcuts and registers the `.sld` file
association. Uninstall through **Settings → Apps → Installed apps**.

Uninstalling keeps your templates and database in `%APPDATA%\SLD`.

### Linux

```bash
chmod +x SLD-x86_64.AppImage
./SLD-x86_64.AppImage
```

If FUSE is not available:

```bash
./SLD-x86_64.AppImage --appimage-extract-and-run
```

The AppImage bundles GTK3 and WebKitGTK; the host does not need WebKit
development packages.

## 3. First launch

SLD starts with a blank label by default. This prevents an old template from
reopening unexpectedly.

To start from an example:

1. Open **File → Open**.
2. Choose a template under `src/examples/`.
3. Open **Data → Import CSV / JSON / Excel**.
4. Choose the matching dataset.
5. Select a record and click **Use selected record**.
6. Click **Print** when ready.

## 4. Templates

A template is a `.sld` JSON document containing:

- label size and DPI
- layout/media settings
- elements: text, rich text, image, barcode, shape, line, table
- optional metadata
- optional groups/layers

Use **File → Save** and **File → Save As** to store templates. Use
**Document information** (`Ctrl+I`) for description, author, company, tags,
revision and custom metadata.

## 5. Data sources

### CSV / TSV

The first row is the header. CSV uses comma; TSV uses tab. UTF-8 and BOM are
supported.

### JSON

Supported shapes:

- an array of objects
- an object containing one array of objects, such as `{ "data": [...] }`

Common envelope keys are preferred: `data`, `rows`, `items`, `records`,
`results`, `values`. Ambiguous multiple arrays are rejected instead of being
silently chosen.

### Excel

XLSX and XLSM are supported. The first worksheet is used. Legacy `.xls` is not
supported.

### SQLite

Open **Data → SQLite CMDB**, choose a `.db`/`.sqlite`/`.sqlite3` file and run a
read-only `SELECT` or `WITH` query.

### SQL Server

Saved connections support:

- server and database
- SQL authentication
- optional TLS (`encrypt=true`)
- read-only queries

Queries run in a transaction that is rolled back. Use a read-only SQL login.
The result is capped at 1000 rows per query.

### Field binding

Use `{{column}}` in text, rich text, barcode data and table cells. The Data
table drives one record at a time in the preview and batch printing.

## 6. Printing

Printer profiles include:

- Zebra / ZPL 203 dpi
- TSPL / XPrinter 203 dpi
- ZPL raster mode

Address formats:

```text
192.0.2.10:9100       raw TCP
tcp://host:9100        explicit TCP
spool:Queue Name       Windows spooler
usb:/dev/usb/lp0       Linux USB device
/dev/usb/lp0           Linux device
file:/tmp/job.zpl      file test sink
```

A virtual printer for testing:

```bash
cd src && go run ./cmd/sld-vprinter -listen 127.0.0.1:9100 -out ./jobs
```

The print dialog supports batch copies, history, duplicate warnings and
best-effort cancellation.

Calibration (offset, gap, media sensor, darkness, speed) is configured in
**Settings → Printers**. Calibration must still be verified on the physical
printer.

## 7. Automations

### File watch

Watch a folder for:

```text
.csv .tsv .json .xlsx .xlsm
```

Processed files move to `processed/`; invalid files move to `error/`.

### SQL poll

Select a saved SQL connection, optional query override, template, printer and
interval. The first run prints new rows; later runs print only unseen rows.

Automations run only when enabled. Use **Run now** for a manual run.

## 8. Integration API

The local HTTP API is **disabled by default**.

Enable it in **Settings → Integration API**, then use the URL and bearer token
shown in **Data → Integration API**.

The API is bound to localhost and is intended for local ERP/MES/automation
integration, not for public exposure.

## 9. Barcode and validation

Supported symbologies include Code 128/39/93, EAN-13/8, UPC-A, ITF/ITF-14,
Codabar, QR, Data Matrix, PDF417 and Aztec. QR error correction is selectable
(L/M/Q/H; default M).

Validation reports:

- missing data fields
- text overflow
- invalid barcode data

Fix validation errors before printing production labels.

## 10. Keyboard shortcuts

| Shortcut | Action |
|---|---|
| `Ctrl+N` | New |
| `Ctrl+O` | Open |
| `Ctrl+S` | Save |
| `Ctrl+Shift+S` | Save As |
| `Ctrl+P` | Print |
| `Ctrl+I` | Document information |
| `Ctrl+C/X/V` | Copy / cut / paste |
| `Ctrl+D` | Duplicate |
| `Ctrl+A` | Select all |
| `Ctrl+Z` | Undo |
| `Ctrl+Shift+Z` | Redo |
| Arrow keys | Nudge 1 mm |
| Shift+Arrow | Nudge 5 mm |
| `F1` | Help |

## 11. Troubleshooting

### App does not start on Windows

- Install/repair WebView2 Runtime.
- Check whether Smart App Control (Windows 11) is blocking unsigned binaries.
- Check AppLocker/WDAC on managed devices.
- Try the per-user installer or ZIP build.
- Check Windows Event Viewer / application logs.

### File association does not open SLD

- Reinstall with the installer.
- Check `HKCU\Software\Classes\.sld`.
- Windows may require **Open with** the first time; default-app protection is
  controlled by Windows.

### SQL Server connection fails

- Verify server, port 1433, database and login.
- Check firewall and SQL Server TCP/IP settings.
- TLS uses Go’s TLS stack; TLS 1.2 and 1.3 are supported.
- `TrustServerCertificate=true` is used for test/internal setups. For stricter
  deployments, certificate validation should be enabled in a future release.
- Use a read-only login.

### Print job is blank or misaligned

- Check printer language/profile (ZPL vs TSPL vs raster).
- Verify label size and DPI.
- Adjust calibration offset/gap.
- Test the same job with `file:` or the virtual printer.

### Fonts or Vietnamese text are wrong

- Use Noto Sans or another installed Unicode font.
- Native ZPL/TSPL may fall back to raster when text contains Unicode; this is
  expected.

## 12. Examples

| Folder | Template | Dataset |
|---|---|---|
| `src/examples/it-asset-a7/` | IT asset A7 / CMDB | SQLite + JSON |
| `src/examples/fixed-asset-tag-4x6/` | Fixed asset tag, landscape | CSV, 50 rows |
| `src/examples/shipping-label-4x6/` | Shipping label, portrait | XLSX, 20 rows |
| `src/examples/product-label-4x6/` | Product label, portrait | JSON, 10 rows |

## 13. Support and license

- Support: support@coresystem.vn
- License: GPL-3.0-or-later; see [LICENSE](../LICENSE)
- Security: see [SECURITY.md](../SECURITY.md)
- Contributing: see [CONTRIBUTING.md](../CONTRIBUTING.md)
- Third-party notices: see [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md)
