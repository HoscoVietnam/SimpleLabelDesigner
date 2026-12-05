# Simple Label Designer — Quick help

Simple Label Designer (SLD) is an open label designer for Windows and Linux.
This help covers the basic workflow. Press **F1** at any time to reopen it.

## 1. Start a label

- **New** creates a blank label. If the current document has unsaved changes,
  SLD asks whether to save first.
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
- Mouse wheel / **Ctrl +/−** zooms; **Ctrl+0** fits the label.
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

Automations print without clicking **Print**; the app must stay open.
Open **Automations** from the toolbar.

Common settings:

- **Name**, **Enabled**, **Template** (empty = current template),
  **Printer**, optional address override and **Interval** (minimum 5 seconds).
- **Run now** executes once immediately.
- Last run and last status are shown per automation.

**File watch**:

- Watches a folder every interval.
- Accepts `.csv`, `.tsv`, `.json`, `.xlsx` and `.xlsm`.
- Imports the file, batch-prints all rows with the selected template, then
  moves it to `processed/`.
- Import failures move the file to `error/`.
- Files are fingerprinted (path + size + modification time) so a processed
  file is not printed twice.

**SQL poll**:

- Uses a saved SQL Server connection from **Data**; passwords remain encrypted.
- The first run prints all rows returned by the query.
- Later runs print only rows not seen before.
- Row identity is a SHA-256 of the row JSON; use `ORDER BY` and a stable key
  so new rows are detected reliably.
- Failed runs do not mark rows as seen; they are retried.

The Local Integration API (`POST /api/v1/print`) can also be called by an ERP,
MES or external script. Duplicate print warnings and print history apply to
manual prints; automations record their prints in the same history.

## 7. Tables

- Double-click a table, or use **Edit table**.
- Add/remove rows and columns.
- Set **Header rows**, border width and cell padding.
- Set header/data horizontal and vertical alignment.
- Set the table font family and size in **Properties**.
- Focus a cell to override its alignment, font family or font size.
  Use `A+` / `A−`, the mouse wheel over the size field, or type a value;
  **All** applies the focused cell's font to every cell.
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
| ITF | Digits only, even number of digits. |
| ITF-14 / EAN-14 | 13 digits (check digit added) or 14 digits with valid check digit. |
| Codabar | Digits and `- $ : / . +`, optional A–D start/stop characters. |
| QR / Data Matrix / PDF417 / Aztec | Text or URL; keep within the 2D capacity (about 1.5–2.9 KB depending on format). |

When you switch symbology, SLD validates the current data. If it is not valid
for the new format, a valid sample is inserted automatically and a note is
shown under **Data**. You can then replace it with your own value. The inline
red message explains the rule when data is invalid; the status-bar validation
panel also reports barcode errors.

QR codes have an **Error correction** setting in Properties:

- **L** — recovers about 7% of damaged data.
- **M** — recovers about 15% (default).
- **Q** — recovers about 25%.
- **H** — recovers about 30%.

Higher levels are more robust but make the QR denser/larger. Use M for normal
labels, Q/H for harsh environments or small prints.

Practical notes:

- 1D barcodes need enough width and a quiet zone; do not make the element too
  narrow or the bars may merge when printed.
- 2D codes need a square-ish area and quiet zone; QR is the usual choice for
  URLs, Data Matrix for small industrial labels.
- Native ZPL/TSPL supports a subset of formats; unsupported formats
  automatically use the raster path for exact output.
- Labelary lists more ZPL symbologies than SLD implements. SLD currently
  supports Code 128, Code 39, Code 93, EAN-13, EAN-8, UPC-A, ITF, ITF-14,
  Codabar, QR, Data Matrix, PDF417 and Aztec. Printer-specific formats can be
  added later without changing the template format.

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
- **Calibration** in printer settings shifts the whole label: set **Offset X/Y**
  in mm when the print is consistently off. Choose **Gap**, **Black mark** or
  **Continuous** to match the media sensor; TSPL also uses the gap distance.

### Network printers (Ethernet / Wi-Fi)

- Use raw TCP port **9100** when the printer supports it: address
  `192.168.1.50:9100` or `hostname:9100`.
- Choose the protocol that matches the printer: **ZPL** (Zebra) or **TSPL**
  (TSC/XPrinter/Gprinter/HPRT and many others).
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

## 11. Integration API

SLD can run a small local HTTP API while the desktop app is open. It is
**disabled by default**. Enable it in **Settings → Integration API** only when
an ERP, MES, script or automation needs to submit print jobs over HTTP.

After enabling, get the URL and bearer token from **Data → Integration API**.

- Default URL: `http://127.0.0.1:7465` (listens only on localhost)
- Token: copy it from the dialog, or read the token file
  (`~/.config/SLD/api.token` on Linux, `%APPDATA%\SLD\api.token` on Windows).
- Every `/api/v1/*` call needs `Authorization: Bearer <token>`.
- `GET /healthz` is public.

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/healthz` | Liveness check |
| GET | `/api/v1/printers` | List printer profile ids |
| POST | `/api/v1/print` | Print one record or a batch |

Single record:

```bash
curl -X POST http://127.0.0.1:7465/api/v1/print \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "template": "it-asset-a7",
    "printer": "zebra-zpl-203-raster",
    "data": {"asset_tag": "IT-0001", "hostname": "WS-HN-001"}
  }'
```

Batch:

```json
{
  "template": "it-asset-a7",
  "printer": "xprinter-tspl-203",
  "rows": [
    {"asset_tag": "IT-0001"},
    {"asset_tag": "IT-0002"}
  ]
}
```

Fields:

- `template`: template id or name; empty uses the current template.
- `printer`: id from `/api/v1/printers`; default `zebra-zpl-203`.
- `address`: optional transport override, e.g. `file:/tmp/label.zpl`,
  `spool:Zebra ZD230`, `192.168.1.50:9100`.
- `copies`: 1–99.
- `data`: one record; `rows`: batch records. If both are present, `rows` wins.
- `data` keys match `{{field}}` placeholders or legacy `binding.field` names.

The API only prints; it does not upload or edit templates, and it does not
query databases. The template must be open or saved in the SLD workspace.
Successful API prints are recorded in **Print history**. For CJK/Vietnamese
text use a **raster** printer profile.

## 12. Shortcuts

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
| `Ctrl++` / `Ctrl+-` | Zoom |
| `F1` | This help |
| `Esc` | Close dialog / clear selection |

## 13. Troubleshooting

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

---

Simple Label Designer is a product of **CORESYSTEM VN**.
