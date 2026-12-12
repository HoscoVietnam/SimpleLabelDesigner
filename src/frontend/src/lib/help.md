# Simple Label Designer — Quick help

Simple Label Designer (SLD) is an open label designer for Windows and Linux.
This help covers the basic workflow. Press **F1** at any time to reopen it.

## 1. Start a label

- **New** creates a blank 150 × 100 mm landscape label. If the current document
  has unsaved changes, SLD asks whether to save first.
- **Settings → Appearance** chooses an accent color profile: Teal, Ocean,
  Violet, Rose, Amber or Graphite. The choice is saved on this workstation.
- **Open** loads a `.sld` template.
- **Save** updates the current document. If it was opened from a `.sld` file,
  the file is updated too.
- **Save As** writes a new `.sld` file and switches the document to it.
- The **Size preset** and **Stock** lists include common shipping sizes
  (2×3, 2×4, 4×4.25, 4×6, 4×8, 6×3, 6×8, A4, A5, A6, A7, Letter) and Custom.
- While a document has unsaved changes, SLD autosaves a draft every ~1 second.
  If the app closes unexpectedly, the next start offers **Restore draft** or
  **Discard draft**. Autosave never overwrites the original `.sld` file; only
  **Save** does.
- **Document information**: click the ⓘ icon next to **Properties → Label** or
  press **Ctrl+I**. Store description, author, company, department, tags,
  revision, notes and custom fields in the `.sld`. Metadata is not printed
  unless you add it as text.

## 2. Canvas basics

- Click an object to select it.
- Drag to move; use the eight handles to resize; use the round handle to rotate.
- **Ctrl+click** adds/removes objects from the selection.
- Drag on empty canvas (or **Alt+drag**) to marquee-select.
- **V** selects the Select tool; **H** selects the Hand tool. In Hand mode,
  left-drag pans. In any mode, **middle-click drag** pans the canvas.
- Mouse wheel / **Ctrl +/−** zooms; **Ctrl+0** fits and resets the pan.
- When zoomed in, use Hand or middle-drag to reach label edges. **Fit** resets
  the view to the centred label.
- Arrow keys nudge the selection (Shift = 5 mm).
- **Ctrl+C / Ctrl+X / Ctrl+V** copy, cut and paste objects or groups.
- **Ctrl+D** duplicates; **Delete** removes.
- **Snap** (toolbar) snaps to the 0.5 mm grid, object edges/centres and the
  label centre. Red dashed guides appear while dragging. Turn it off for free
  positioning.
- In **Layers**, double-click a group name to rename it. Use the ↑ / ↓ buttons
  on a group row to move the whole group up or down in layer order.

## 3. Objects

Use the **Objects** panel on the left:

- **Text** — single-line text.
- **Rich text** — multiple lines with per-run bold, italic, underline,
  strikethrough, highlight, font, size, colour, sub/superscript and lists.
- **Barcode / QR Code** — choose symbology and data.
- **Image** — PNG, JPEG, GIF or SVG (SVG is rasterised on import).
- **Table** — rows/columns, header rows, borders, cell padding and alignment.
- **Shapes and lines** — rectangles, rounded rectangles, ellipses, triangles,
  diamonds, pentagons, hexagons, stars, arrows and lines.

Double-click a text, rich text or table object to edit its content.
The **Properties** panel on the right edits exact position, size, rotation,
style and data binding.

## 4. Text and rich text

- The rich-text editor has a **Field** menu for dataset columns and a **Token**
  menu for `{{serial}}`, `{{date}}`, `{{time}}` and `{{datetime}}`.
- Bullet/numbered lists apply to the selected lines only.
- **Apply** writes the content back to the label; **Cancel** discards edits.
- Fonts can be the embedded Noto Sans or any font installed on the system.
  CJK text (Korean, Chinese, Japanese, Taiwanese) uses a system CJK fallback.

## 5. Data fields and databases

Open **Data** to load records. SLD is not tied to a particular database or
industry; any table with columns works:

- CSV, TSV, JSON and Excel (`.xlsx` / `.xlsm`).
- SQL Server read-only queries. **Encrypt connection (TLS)** is checked by
  default for new connections; uncheck it only if the server does not support TLS.
  Queries run in a rollback transaction; use a read-only database login where possible.
- Local SQLite database files (`.db`, `.sqlite`, `.sqlite3`) with
  `SELECT` / `WITH` queries. This can be a CMDB, inventory, ERP extract,
  product catalogue or any other table.

Field placeholders use double braces: `{{column}}`. They work in text,
rich text, barcode data and table cells. For example:

```text
Item: {{item_name}}
Serial: {{serial}}
Notes: {{notes}}
```

In a table cell, type `{{column}}` or focus the cell and use the **Field**
menu. The **Data** table selects which record is shown in the canvas and
preview. The active dataset is cleared when you create a new label or open
another template, so previews and print scopes always match the current work.

Dynamic tokens work without a dataset column:

- `{{serial}}` — serial number for the current record. Set **Start**, **Step**
  and **Padding** in **Properties → Label → Serial numbering**.
- `{{serial:5}}` — override padding for this token.
- `{{date}}`, `{{time}}`, `{{datetime}}` — current date/time.
- Custom formats: `{{date:DD/MM/YYYY}}`, `{{time:HH:mm}}`,
  `{{datetime:YYYY-MM-DD HH:mm}}`. Go layouts such as `02/01/2006` also work.

If a dataset has a column with the same name (for example `serial` or `date`),
the column value wins over the dynamic token.

SLD validates the current record as you edit: missing fields, text that does
not fit its box and invalid barcodes appear as an **issue** count in the status
bar. Click it to review; the print dialog also shows a warning before sending.

## 6. Automations

Automations print without pressing **Print**. They run while the desktop app is
open, or while the Windows service `SLDService` is running in headless mode.
Open **Automations** from the toolbar.

### Shared settings

- **Name**, **Enabled**, **Template** (empty = current template), **Printer**,
  optional **Address** override and **Interval** (minimum 5 seconds).
- **Run now** executes once immediately; use it to test a new automation.
- Last run and last status are shown per automation.
- Each printed row is recorded in `print_jobs` with an idempotency key, so a
  retry after a restart does not print the same row twice. Failed jobs are
  retryable.
- For Vietnamese/CJK text, use a raster printer profile or verify the printer
  font supports the characters.

### File watch

- Watches a folder every interval for `.csv`, `.tsv`, `.json`, `.xlsx` and
  `.xlsm`.
- Imports the file, batch-prints all rows with the selected template, then moves
  the file to `processed/`.
- Import failures move the file to `error/`.
- Files are fingerprinted (path + size + modification time) so a processed file
  is not printed twice.
- Write new files to a temporary name and rename/move them into the watched
  folder only when complete. A partially written CSV may be imported as an
  error.

Example workflow:

```text
ERP writes  C:\SLD\inbox\orders-2026-12-07.csv.tmp
ERP renames to C:\SLD\inbox\orders-2026-12-07.csv
SLD prints all rows -> C:\SLD\inbox\processed\orders-2026-12-07.csv
```

### SQL poll

- Uses a saved SQL Server connection from **Data**; the password stays
  encrypted in the workspace database.
- The query should return the rows to print and may contain `{{watermark}}`.
  Set **Watermark column** to the numeric/date/time column used for incremental
  polling. After a successful run SLD stores the maximum value from the printed
  rows.

```sql
SELECT OrderNo, Customer, Address, Qty, Lot
FROM dbo.Orders
WHERE UpdatedAt > '{{watermark}}'
ORDER BY UpdatedAt
```

- Both `'{{watermark}}'` and the bare `{{watermark}}` form are accepted; SLD
  adds/escapes the SQL quotes itself.
- The first run has an empty watermark, so the query should handle that (or
  start with a sensible value).
- If the query has no `{{watermark}}`, SLD still uses row hashes so already
  printed rows are skipped. Use `ORDER BY` and a stable key for reliable
  detection.
- Failed runs do not mark rows as seen; they are retried on the next interval.
- Status `no new rows` means the poll ran correctly but there was nothing new.
- Test with **Run now** and check the last status before enabling the schedule.

### Connector data formats

Use **Load columns** in a SQL poll, then choose a format per column. Formats run
before values are bound to the template:

- **Text** — trim, upper/lower/title case, prefix/suffix, max length, default
  for empty values and regex replacement.
- **Number** — decimals, thousands separator, decimal separator and prefix/suffix.
- **Date / time** — ISO, date, datetime or Unix input; output layout and timezone.
- **Boolean** — custom true/false labels such as `Yes` / `No`.
- **Concatenate** — join other columns into a derived token.

Raw values are still used for watermark and duplicate detection. Formats are
optional; a connector without formats uses the original query values.

### Operations

- Automations require the app or `SLDService` to be running. The tray shows
  service state; `sld-cli` can be used for one-off jobs.
- Service logs are in `%PROGRAMDATA%\SLD\logs` on Windows.
- Disable an automation before editing its query or template if you do not want
  a partially edited job to run.

## 7. Tables

- Double-click a table, or use **Edit table**.
- Add/remove rows and columns.
- Set **Header rows**, border width and cell padding.
- Use the quick alignment buttons in **Edit table**:
  - **Header**, **Data** and **Cell** each have left/centre/right and
    top/middle/bottom buttons; the ↺ button resets to inherit.
  - **All cells** copies the focused cell's alignment to every cell.
- Column widths and row heights are editable in the table grid header/left
  column (mm). They also update the table element size.
- **Fit rows** grows row heights to fit the current cell text so wrapped text is
  not clipped by the table frame.
- Set the table font family and size in **Properties**.
- Focus a cell to override its alignment, font family or font size.
  Use `A+` / `A−`, the mouse wheel over the size field, or type a value;
  **All fonts** applies the focused cell's font to every cell.
- **Field** inserts a dataset column into the focused cell.

## 8. Barcode data and validation

Open **Settings → Barcode symbologies** to choose which formats appear in the
barcode Properties menu. Common 1D/2D formats are enabled by default; enable
extra formats only when needed.

| Symbology | Data rules |
|---|---|
| Code 128 | Printable ASCII, variable length. |
| Code 39 / Code 93 | `0-9`, `A-Z`, space, `- . $ / + %`; uppercase, no `*`. |
| EAN-13 | 12 digits (check digit added) or 13 digits with valid check digit. |
| EAN-8 | 7 digits (check digit added) or 8 digits with valid check digit. |
| UPC-A | 12 digits with valid check digit. |
| UPC-E | 6 digits (number system 0), 7 digits (number system + 6), or 8 digits with check digit. |
| GS1-128 | GS1 element string with `(AI)value` groups, or raw data using `|` as FNC1. |
| GS1 DataBar | GTIN: 13 digits or 14 digits with check digit, optionally `(01)` prefixed. |
| GS1 DataBar Limited | GTIN starting with 0 or 1; 13 digits or 14 digits with check digit. |
| ITF | Digits only, even number of digits. |
| ITF-14 / EAN-14 | 13 digits (check digit added) or 14 digits with valid check digit. |
| Codabar | Digits and `- $ : / . +`, optional A–D start/stop characters. |
| QR / Data Matrix / PDF417 / Aztec | Text or URL; keep within the 2D capacity (about 1.5–2.9 KB depending on format). |

When you switch symbology, SLD validates the data. If the barcode is bound to
a dataset field, validation uses that field's value in the current record, not
the static sample. If it is not valid for the new format, a valid sample is
inserted automatically only for unbound barcodes; a bound barcode shows the
field name and value so you can pick a compatible field or symbology. You can then replace it with your own value. The inline
red message explains the rule when data is invalid; the status-bar validation
panel also reports barcode errors.

QR codes have an **Error correction** setting in Properties:

- **L** — recovers about 7% of damaged data.
- **M** — recovers about 15% (default).
- **Q** — recovers about 25%.
- **H** — recovers about 30%.

Higher levels are more robust but make the QR denser/larger. Use M for normal
labels, Q/H for harsh environments or small prints.

Scanner output can differ from the text you typed even when the symbol is
correct. Common cases:

- **EAN-13 / EAN-8 / ITF-14**: SLD adds the mandatory GTIN check digit. Many
  scanners transmit it as the last digit. Turn off *transmit check digit* in
  the scanner if your application needs the body only.
- **UPC-A**: the symbol may be reported as EAN-13 with a leading `0`. This is a
  scanner setting (`UPC-A as EAN-13`); disable it to receive 12 digits.
- **UPC-E**: many scanners expand UPC-E to UPC-A by default. For example,
  `04252614` (UPC-E) expands to `042100005264` (UPC-A). Disable *UPC-E
  expansion / UPC-E to UPC-A* if you need the 8-digit value.
- **ITF-14**: the 14th digit is the check digit.
- **Codabar**: some scanners transmit the A-D start/stop characters. SLD adds
  them automatically when missing; disable *transmit start/stop* if needed.
- **Code 39**: SLD does not add the optional Code 39 checksum, so scanners
  return exactly the data you typed.
- **GS1-128 / GS1 DataBar**: the scanner may include or omit AI parentheses,
  GS separators or the symbology identifier depending on its settings.

These are scanner reporting options, not SLD encoding errors.

Practical notes:

- 1D barcodes need enough width and a quiet zone; do not make the element too
  narrow or the bars may merge when printed.
- 2D codes need a square-ish area and quiet zone; QR is the usual choice for
  URLs, Data Matrix for small industrial labels.
- Native ZPL/TSPL supports a subset of formats; unsupported formats
  automatically use the raster path for exact output.
- Labelary lists more ZPL symbologies than SLD implements. SLD currently
  supports Code 128, GS1-128, Code 39, Code 93, EAN-13, EAN-8, UPC-A, UPC-E,
  GS1 DataBar, GS1 DataBar Limited, ITF, ITF-14, Codabar, QR, Data Matrix,
  PDF417 and Aztec. Printer-specific formats can be added later without
  changing the template format.

## 9. Preview, print and printer setup

- **Preview** renders the full page/media and lets you step through records
  with **◀ Prev / Next ▶** or the left/right arrow keys. The frame stays in
  place while the next record is prepared.
- **Print** sends the label to the selected printer. Use **Copies** and the
  print scope (current record or all records) as needed.
- If the same label content was already printed, SLD shows a duplicate warning
  and lets you choose **Print anyway** or cancel. **Settings → Print history**
  lists recent prints and can be cleared.
- For a batch, **Cancel remaining** stops before the next label. Labels already
  sent to a raw TCP printer or spooler cannot be recalled.
- Raster mode is the most reliable choice for Unicode/CJK and complex layouts.
  Native ZPL/TSPL is faster but depends on printer fonts and command support.
- **Export** offers **Current record**, **Record range** and **All records**.
  Enter the first and last record for a range (for example `1`–`10`). PNG,
  SVG and JPEG batch exports produce a ZIP; the default file name includes the
  range and format, such as `shipping-label-4x6-1-10-svg.zip`, so it does not
  overwrite an all-records or differently formatted export.
- **Calibration** in printer settings shifts the whole label: set **Offset X/Y**
  in mm when the print is consistently off. Choose **Gap**, **Black mark** or
  **Continuous** to match the media sensor; TSPL also uses the gap distance.

### Network printers (Ethernet / Wi-Fi)

- Use raw TCP port **9100** when the printer supports it: address
  `192.168.1.50:9100` or `hostname:9100`.
- Choose the protocol that matches the printer: **ZPL native**, **TSPL
  native**, or **Raster fallback (ZPL)**.
- Use **+ New printer** to create as many profiles as you need. Each profile
  has its own address, DPI, label size, protocol, darkness, speed and
  calibration. This allows one desktop to drive several printers with the same
  template but different media sizes.
- Set the correct **DPI** and label width/height in the printer profile.
- **Test connection** checks TCP reachability; also verify the printer has
  raw port 9100 enabled and no firewall/VLAN blocks it.
- For CJK, Vietnamese or complex graphics, prefer **raster** mode.

### USB / local printers

- **Windows spooler**: install the printer driver and note the exact queue
  name in *Printers & scanners*. Use an address such as
  `spool:Zebra ZD230` (RAW data through the Windows spooler). No IP is needed.
- **Linux USB**: use the device path, usually `/dev/usb/lp0` (or `lp1`).
  The user must be able to write to it; add the account to the `lp` group or
  adjust the udev rule/permissions.
- **File transport**: `file:/tmp/label.zpl` writes the job to disk and is useful
  for testing without a printer.
- Native mode is only as good as the printer's font/command support; switch to
  raster if text or barcodes are missing/garbled.

## 10. Import printer code

**Import code** accepts ZPL, EPL and TSPL, either pasted or from a file.
SLD creates editable objects for supported commands and reports warnings for
commands it cannot represent (for example raster graphics or vendor-specific
extensions). Auto-detect tries every supported language.

## 11. HTTP / Local Integration API

SLD can run a small local HTTP API so an ERP, MES, WMS or script can submit
print jobs. It is **disabled by default**. Enable it in
**Settings → Integration API**.

### Enable and authenticate

- Default URL: `http://127.0.0.1:7465` (localhost only).
- In the desktop app, copy the URL and token from **Data → Integration API**.
- Every `/api/v1/*` request needs:

```http
Authorization: Bearer <token>
```

- `GET /healthz` is public.
- To accept requests from another machine, set `SLD_API_ADDR=0.0.0.0:7465`
  before starting SLD, open the firewall only for the ERP host, and use a
  strong token. Do not expose this API directly to the Internet; use a VPN or
  an HTTPS reverse proxy.

Token locations:

| Mode | Token file |
|---|---|
| Desktop, Windows | `%APPDATA%\SLD\api.token` |
| Desktop, Linux | `~/.config/SLD/api.token` |
| Windows service, LocalSystem | `C:\Windows\System32\config\systemprofile\AppData\Roaming\SLD\api.token` |

The service token is separate from the desktop token. For a production
deployment use a dedicated service account and protect its profile.

### Endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/healthz` | Liveness check |
| GET | `/api/v1/printers` | List built-in and custom printer profiles |
| POST | `/api/v1/print` | Print one record or a batch |

### Single record

```bash
curl -X POST http://127.0.0.1:7465/api/v1/print \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "template": "it-asset-a7",
    "printer": "zebra-zpl-203",
    "data": {"asset_tag": "IT-0001", "hostname": "WS-HN-001"}
  }'
```

### Batch

```bash
curl -X POST http://127.0.0.1:7465/api/v1/print \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "template": "it-asset-a7",
    "printer": "xprinter-tspl-203",
    "rows": [
      {"asset_tag": "IT-0001"},
      {"asset_tag": "IT-0002"}
    ]
  }'
```

### Idempotency

Add `idempotencyKey`. A retry with the same key returns the existing job
instead of printing again:

```json
{
  "template": "it-asset-a7",
  "printer": "zebra-zpl-203",
  "idempotencyKey": "SO-1001",
  "data": {"OrderNo": "SO-1001", "Customer": "ACME"}
}
```

Response for a duplicate:

```json
{"ok": true, "duplicate": true, "job_id": "job_..."}
```

### Custom printer

Use the ID from `GET /api/v1/printers`. A custom profile can target a different
media size or printer:

```json
{
  "template": "it-asset-a7",
  "printer": "prn_erp_60x40",
  "address": "192.168.1.60:9100",
  "data": {"asset_tag": "IT-0001"}
}
```

### Request fields

| Field | Meaning |
|---|---|
| `template` | Template ID or name; empty uses the current template. |
| `printer` | Built-in or custom printer profile ID. |
| `address` | Optional transport override: `192.168.1.50:9100`, `file:/tmp/job.zpl`, `spool:Zebra ZD230`. |
| `copies` | 1–99. |
| `data` | One record. Keys match `{{field}}` placeholders. |
| `rows` | Batch records. If both `data` and `rows` are present, `rows` wins. |
| `idempotencyKey` | Optional safe-retry key. |

### Errors

| HTTP | Code | Meaning |
|---|---|---|
| 400 | `INVALID_JSON` | Body is not valid JSON or has unknown fields. |
| 400 | `INVALID_COPIES` | Copies outside 1–99. |
| 400 | `PRINTER_NOT_FOUND` | Printer ID is not in the profile list. |
| 401 | `UNAUTHORIZED` | Missing/invalid bearer token. |
| 404 | `TEMPLATE_NOT_FOUND` | Template ID/name is not available. |
| 502 | `PRINT_FAILED` | Template rendered but sending failed. |

Body size is limited to 4 MB. Batch responses stay open until all labels have
been sent, so very large batches can take minutes.

## 12. CLI mode

`sld-cli` prints, exports and validates without the GUI. It uses the same
templates, datasets, renderer and printer profiles as the desktop app.

### Install and verify

The installer adds the CLI to PATH:

```text
C:\Program Files\Simple Label Designer\bin\sld-cli.exe        machine install
%LOCALAPPDATA%\Programs\Simple Label Designer\bin\sld-cli.exe  user install
```

Open a new terminal after installation, then check:

```bash
sld-cli version
sld-cli printers
sld-cli templates
```

If `sld-cli` is not found, open a new terminal or add the `bin` folder to PATH
manually.

### Commands

```text
sld-cli print     --template <file.sld> | --template-id <id-or-name> [options]
sld-cli export    --template <file.sld> --data <file> --format pdf|svg|png|jpeg --output <file>
sld-cli validate  --template <file.sld> | --template-id <id-or-name> [--data <file>]
sld-cli printers  [--json]
sld-cli templates [--json]
sld-cli version
```

### Print examples

Print the first record of a CSV to a Zebra over TCP:

```bash
sld-cli print \
  --template fixed-asset.sld \
  --data assets.csv \
  --printer zebra-zpl-203 \
  --address 192.168.1.50:9100
```

Print all records to a TSPL printer:

```bash
sld-cli print \
  --template fixed-asset.sld \
  --data assets.csv \
  --printer xprinter-tspl-203 \
  --address 192.168.1.60:9100 \
  --all
```

Use a template from the template library by ID:

```bash
sld-cli print --template-id tpl_cmdb_asset_a7 --data assets.csv --all
```

Render only, do not send (useful for testing and CI):

```bash
sld-cli print --template fixed-asset.sld --data assets.csv --dry-run --json
```

Safe retry from an ERP script:

```bash
sld-cli print --template-id tpl_cmdb_asset_a7 --data order.csv \
  --idempotency-key SO-1001
```

Use a custom printer profile:

```bash
sld-cli print --template fixed-asset.sld --data assets.csv \
  --printer prn_erp_60x40 --address 192.168.1.60:9100
```

### Export examples

Single PDF:

```bash
sld-cli export --template fixed-asset.sld --data assets.csv \
  --format pdf --output label.pdf
```

All records to one multi-page PDF:

```bash
sld-cli export --template fixed-asset.sld --data assets.csv \
  --all --format pdf --output labels.pdf
```

All records to a ZIP of PNG/JPEG/SVG:

```bash
sld-cli export --template fixed-asset.sld --data assets.csv \
  --all --format png --output labels.zip
```

### Validate

```bash
sld-cli validate --template fixed-asset.sld --data assets.csv
sld-cli validate --template-id tpl_cmdb_asset_a7 --data assets.csv --json
```

Validation checks missing fields, text overflow and barcode errors. Exit code
is non-zero when an error is found.

### Print options

| Option | Meaning |
|---|---|
| `--template` | Path to a `.sld` file. |
| `--template-id` | Template ID or name in SQLite, then the template library folder. |
| `--data` | CSV, TSV, JSON, XLSX or XLSM. First row is the header. |
| `--printer` | Printer profile ID; default `zebra-zpl-203`. |
| `--address` | Override printer address. |
| `--copies` | 1–99 copies per record. |
| `--all` | Print every row. |
| `--index` | 1-based record index for a single print. |
| `--mode` | `native` or `raster` override. |
| `--dpi` | `203`, `300` or `600` override. |
| `--dry-run` | Render but do not send. |
| `--json` | Machine-readable summary. |
| `--log` | Append a JSON-lines job log. |
| `--idempotency-key` | Safe retry key; stored in `print_jobs`. |
| `--store` | Override the workspace database path. |

Data files are the same formats as the GUI: CSV, TSV, JSON, XLSX and XLSM.
The header row becomes field names, e.g. `asset_tag,hostname,owner`.

### Workspace and service database

- Desktop/CLI default: `%APPDATA%\SLD\sld.db` on Windows,
  `~/.config/SLD/sld.db` on Linux.
- Windows machine service: `%PROGRAMDATA%\SLD\sld.db`.
- To use the service database from an elevated terminal:

```powershell
sld-cli printers --store "C:\ProgramData\SLD\sld.db"
sld-cli templates --store "C:\ProgramData\SLD\sld.db"
```

- Templates in the shared folder are found by `--template-id` even if they are
  not in SQLite. Configure the folder in **Settings → Template library**.

### Exit codes and automation

- Exit `0` = success; non-zero = failure.
- Use `--json` for scripts, `--log` for an audit trail.
- For scheduled jobs, prefer the Windows service. `sld-service.exe` runs
  `sld.exe --headless` and survives logout; the tray shows its state.
- `sld-cli` is one-shot. It does not keep a queue or run automations.

## 13. Shortcuts

| Shortcut | Action |
|---|---|
| `Ctrl+N` | New label |
| `Ctrl+O` | Open |
| `Ctrl+S` | Save |
| `Ctrl+Shift+S` | Save As |
| `Ctrl+Z` / `Ctrl+Shift+Z` | Undo / redo |
| `Ctrl+C` / `Ctrl+X` / `Ctrl+V` | Copy / cut / paste |
| `Ctrl+D` | Duplicate |
| `Ctrl+A` | Select all |
| `Ctrl+0` | Fit label |
| `Ctrl++` / `Ctrl+-` | Zoom label |
| `V` / `H` | Select tool / Hand tool |
| Middle-drag | Pan the canvas in any tool |
| `Ctrl++` / `Ctrl+-` / `Ctrl+0` | Zoom help when Help is open |
| `F1` | This help |
| `Esc` | Close dialog / clear selection |

## 14. Troubleshooting

- If an imported template is blank, check the warning list: the source may use
  commands that are not represented yet.
- If CJK text shows boxes, install a CJK font (for example Noto Sans CJK,
  Microsoft YaHei, Malgun Gothic, Meiryo or Droid Sans Fallback). SLD also
  tries these automatically.
- If a printer prints garbled text in native mode, switch the printer to
  **raster** mode for exact Unicode output.
- If labels are consistently shifted, use **Settings → Printers → Calibration**
  and adjust offset X/Y in 0.5 mm steps. If the printer feeds extra labels,
  check the media sensor type and gap distance.
- If the app closed unexpectedly, choose **Restore draft** on the next start.
  Drafts are in `~/.config/SLD/draft.json` on Linux and
  `%APPDATA%\SLD\draft.json` on Windows.
- The workspace database lives in `~/.config/SLD/sld.db` on Linux and
  `%APPDATA%\SLD\sld.db` on Windows.
- **Codabar**: digits and `- $ : / . +`; optional A-D start/stop characters are
  added automatically. `SLD-000123` is not valid Codabar because S/L/D are not
  allowed in the data body.
- **GS1 DataBar / DataBar Limited**: needs a numeric GTIN (13 or 14 digits).
  A barcode bound to a text field such as `asset_tag` (`A-001`) will show a
  validation error with the field value.
- **API 401**: copy the token again. The desktop and service tokens are
  different. For a machine service, read the token from the service account
  profile or run the service under a dedicated account.
- **API 404**: the template ID/name is not in the service database or the
  shared template folder. Run `sld-cli templates --store ...` to verify.
- **API 400 PRINTER_NOT_FOUND**: use an ID from `GET /api/v1/printers`; custom
  profiles must be saved first.
- **CLI not found**: open a new terminal after installation, or add
  `...\Simple Label Designer\bin` to PATH.

---

Simple Label Designer is a product of **CORESYSTEM VN**.
