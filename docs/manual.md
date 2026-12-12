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

Download the Windows installer or ZIP from GitHub Releases. One installer asks
whether to install for all users or only the current user. Setup starts without
UAC; administrator approval is requested only for the all-users option.

- **Only me (default):** `%LOCALAPPDATA%\Programs\Simple Label Designer`,
  tray startup for the current user, and `bin` on the user PATH. No Windows
  service and no UAC prompt.
- **All users:** `%ProgramFiles%\Simple Label Designer`, Windows service
  `SLDService`, tray startup for every user, shared templates in
  `%PROGRAMDATA%\SLD`, and `bin` on the machine PATH.

A restart is recommended on the finish page so the tray and service start
automatically. Choose restart later if you still have work open.

It creates Start Menu and Desktop shortcuts and registers the `.sld` file
association. Uninstall through **Settings → Apps → Installed apps**.

Uninstalling keeps your templates and database in `%APPDATA%\SLD`.

### Linux

```bash
chmod +x SLD-1.2.0-linux-x64.AppImage
./SLD-1.2.0-linux-x64.AppImage
```

If FUSE is not available:

```bash
./SLD-1.2.0-linux-x64.AppImage --appimage-extract-and-run
```

The AppImage bundles GTK3 and WebKitGTK; the host does not need WebKit
development packages.

## 3. First launch

SLD starts with a blank label by default. This prevents an old template from
reopening unexpectedly. New blank labels are 150 × 100 mm in landscape; existing
templates keep their saved orientation.

Choose an accent color in **Settings → Appearance**. The setting is stored on
the current workstation.

To start from an example:

1. Open **File → Open**.
2. Choose a template under `examples/`.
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

Every `.sld` template has an `id` in addition to its display name. The ID is
shown in the template manager and can be used by CLI/API:

```bash
sld-cli print --template-id tpl_xxx ...
```

The template manager is opened from the grid button next to **Settings**. Set
the template folder in **Settings → Template library**. The manager scans
`.sld` files, caches thumbnails and opens a template with one click.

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

### Connector data formats

A SQL connector can format each result column before the row is bound to the
template. Open the connector, click **Load columns**, then choose a column and a
format type:

- **String** — trim, upper/lower/title case, maximum length, prefix, suffix and
  default value.
- **Number** — 0–10 decimals, thousands separator, decimal separator, prefix and
  suffix.
- **Date** — input layout (ISO/RFC3339, date, datetime, Unix or custom), output
  layout, timezone, prefix and suffix.
- **Boolean** — custom true/false labels.
- **Regex** — pattern and replacement.
- **Concat** — ordered fields joined by a separator.

Formats are applied to a copy of each row before template binding. The seen-row
filter and SQL watermark still use the original values. Formats are validated
when you save the connector and stored in the local database.

### Field binding

Use `{{column}}` in text, rich text, barcode data and table cells. The Data
table drives one record at a time in the preview and batch printing.

### Code generator

Document settings include a code generator for lot/serial codes:

- Pattern, for example `GTX-{{product}}-{{seq:6}}-{{check}}`
- Scope: template, product, lot or global
- Start, step, padding
- Reset: never, daily, monthly, yearly

Use `{{code}}` in text, barcode data or table cells. The sequence is stored in
SQLite and consumed only by an actual print; previews and exports peek at the
next value. A reprint should use the stored code or a new sequence key.

## 6. Printing

Printer profiles are user-extensible. Built-in templates:

- ZPL native
- TSPL native
- ZPL raster fallback

Use **Printer settings → + New printer** to add a profile with its own name,
address, protocol, DPI, media size, darkness, speed and calibration. The same
template can then be printed to multiple printers with different label sizes.
300 dpi and 600 dpi are selectable per profile and via the CLI `--dpi` flag.

Scanner output may include mandatory symbol characters (EAN/UPC/ITF-14 check
digits, Codabar start/stop, UPC-E expansion) or a leading `0` for UPC-A
reported as EAN-13. These are scanner settings, not SLD encoding errors. Code
39 is encoded without the optional checksum so its data is returned exactly.

Supported 1D formats include Code 128, GS1-128, Code 39, Code 93, EAN-13,
EAN-8, UPC-A, UPC-E, GS1 DataBar, GS1 DataBar Limited, ITF, ITF-14 and
Codabar. GS1-128 accepts `(01)123...(10)LOT` element strings; a raw string may
use `|` as an FNC1 separator. GS1 DataBar accepts a GTIN with an optional
`(01)` prefix.

Export supports PNG, JPEG, SVG (vector), PDF (vector, outlined text) and multi-record PDF/ZIP.
The Export dialog chooses **Current record**, a **Record range** (for example
1–10) or **All records**, plus a format; `.sld` templates use **Save As**, not
Export. PNG/SVG/JPEG batches are saved as a ZIP whose default name includes the
range and format (`label-all-svg.zip`, `label-1-10-svg.zip`). When data is
loaded, the status bar has `<<` / `>>` buttons to jump to the first or last
record.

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
go run ./cmd/sld-vprinter -listen 127.0.0.1:9100 -out ./jobs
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
| `examples/it-asset-a7/` | IT asset A7 / CMDB | SQLite + JSON |
| `examples/fixed-asset-tag-4x6/` | Fixed asset tag, landscape | CSV, 50 rows |
| `examples/shipping-label-4x6/` | Shipping label, portrait | XLSX, 20 rows |
| `examples/product-label-4x6/` | Product label, portrait | JSON, 10 rows |

## 13. Support and license

- Support: support@coresystem.vn
- License: GPL-3.0-or-later; see [LICENSE](../LICENSE)
- Security: see [SECURITY.md](../SECURITY.md)
- Contributing: see [CONTRIBUTING.md](../CONTRIBUTING.md)
- Third-party notices: see [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md)
