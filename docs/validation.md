# Validation summary

This is a public summary of SLD 1.2.0 validation. Hostnames, internal addresses
and credentials are intentionally omitted. Detailed engineering logs remain in
the private repository.

## Scope

Validated areas:

- Linux distribution compatibility and AppImage startup
- Windows 10 22H2 x64 and Windows 11 x64
- Windows single installer: current-user and all-users scopes
- Accent color profiles and landscape defaults
- Connector data formats before template binding
- Template library, export ranges, barcodes and table rendering
- CLI, HTTP API, SQL connector, idempotency and service restart
- Headless service query, formatting and print output
- 1000-label batch printing and throttled printer simulation
- CSV, TSV, JSON, XLSX, SQLite and SQL Server data flows

## 1.2.0 functional validation

| Area | Result |
|---|---|
| Accent profiles: Teal, Ocean, Violet, Rose, Amber, Graphite | PASS |
| Accent persists per workstation and applies to selection/rulers | PASS |
| New blank document: 150 × 100 mm landscape | PASS |
| Existing templates keep saved orientation | PASS |
| Connector formats: string trim/case/prefix/suffix | PASS |
| Connector formats: number decimals/thousands/suffix | PASS |
| Connector formats: date layout/timezone | PASS |
| Connector formats: boolean labels | PASS |
| Connector formats: regex replacement | PASS |
| Connector formats: concatenated fields | PASS |
| Formats stored in `connectors.formats_json` and survive reopen | PASS |
| Raw values still drive seen-row filter and SQL watermark | PASS |
| Native ZPL text is emitted for ASCII formatted values | PASS |
| Windows 11 upgrade 1.1.0 → 1.2.0 and uninstall/reinstall | PASS |
| Windows service, tray and GUI start after upgrade | PASS |
| Integration API health, 401 without token, authorized print | PASS |
| Headless service SQL query, formatting and print sink | PASS |
| Go tests, `go vet`, frontend check and build | PASS |

The 1.2.0 Windows installer is unsigned. Test machines had no Smart App Control
interference; see the known limitations. Windows 10 22H2 x64 keeps the 1.1.0
baseline because 1.2.0 does not change the print transport or data-source stack.

## 1.1.0 Linux distribution matrix (compatibility baseline)

| Distribution | Method | Result |
|---|---|---|
| Fedora Linux 45 | AppImage | PASS |
| AlmaLinux 9.9 | native Wails + AppImage | PASS |
| AlmaLinux 10.3 | AppImage | PASS |
| openSUSE Leap 16.1 | AppImage | PASS |
| Debian GNU/Linux 13 | AppImage | PASS |

The 1.1.0 AppImage (`SLD-1.1.0-linux-x64.AppImage`) remains the compatibility
baseline. It bundles GTK3, WebKitGTK and helper processes; the host does not
need WebKit development packages. The 1.2.0 AppImage was built and its
Go/frontend test suites were run on AlmaLinux 9.9.

## 1.1.0 functional validation

| Area | Result |
|---|---|
| Template library: thumbnails, search, stable IDs, configurable/shared folder | PASS |
| Export current record / range / all records | PASS |
| ZIP naming by range and format | PASS |
| UPC-E, GS1-128, GS1 DataBar, GS1 DataBar Limited | PASS |
| Code 39 exact data (no optional checksum) | PASS |
| Table vertical alignment and rich-text ink bounds | PASS |
| Canvas Select/Hand tools and middle-button pan | PASS |
| CLI print, export, validate, printers, templates | PASS |
| HTTP API single/batch print and idempotency | PASS |
| SQL connector and service restart without duplicate rows | PASS |
| Service resource stability under API load | PASS |
| Windows current-user install/uninstall | PASS |
| Windows all-users install/uninstall | PASS |
| Windows current-user attempt over a machine install | Blocked with exit 1603 |

## Export validation

- PDF: one page for a single A7 label, 74 × 105 mm, text outlined and no
  embedded fonts.
- SVG: valid vector output and correct viewBox.
- PNG: 591 × 839 px at the tested A7/203 dpi settings.
- 100 records → 100-page PDF (4,942,163 bytes).
- 100 records → ZIP with 100 PNG files (5,370,116 bytes).
- Range export keeps original record numbers in ZIP entry names, for example
  records 5–10 produce `label-0005.*` through `label-0010.*`.

## Windows installer

One installer handles both scopes and starts without UAC (`asInvoker`).

| Scenario | Result |
|---|---|
| `/S /CurrentUser` | Installs under `%LOCALAPPDATA%\Programs\Simple Label Designer`; no service; user startup shortcut; PATH HKCU |
| `/S /AllUsers` | Installs under `%ProgramFiles%\Simple Label Designer`; service `SLDService` Running; common startup; PATH HKLM |
| Uninstall current-user | Removes install directory, shortcut, PATH and HKCU uninstall entry; keeps `%APPDATA%\SLD` |
| Uninstall all-users | Removes service, Program Files, common startup, PATH and HKLM uninstall entry; keeps `%APPDATA%\SLD` |
| `/S /CurrentUser` with machine install present | Exit 1603; machine install unchanged |

The installer asks for administrator approval only after **All users** is
selected. The finish page recommends a restart so the tray and service startup
entries take effect.

## 1000-label stress (1.0.0 baseline)

Template: IT asset A7 / CMDB data.

| Metric | Result |
|---|---:|
| Records | 1000 |
| Duration | 96.5 s |
| Throughput | 10.37 labels/s |
| Payload size | 124,247 bytes/label |
| Total payload | ~122 MB |
| Print errors | 0 |
| Missing jobs | 0 |
| Windows RSS peak | ~74 MB |
| Windows CPU peak | ~103% of one core |
| Virtual-printer RSS | ~13 MB |
| Virtual-printer CPU | <0.6% |

No memory growth was observed after the batch completed.

## Throttled printer simulation

### 6 ips / 152 mm/s

| Metric | 200 labels | 500 labels |
|---|---:|---:|
| Duration | 140.5 s | 352.2 s |
| Rate | 1.424 labels/s | 1.420 labels/s |
| Median interval | 0.706 s | 0.706 s |
| Windows RSS peak | 120.4 MiB | 120.8 MiB |
| Windows CPU average | 13.0% of one core | 12.9% of one core |

### 4 ips / 102 mm/s

| Metric | 200 labels | 500 labels |
|---|---:|---:|
| Duration | 225.9 s | 568.8 s |
| Rate | 0.885 labels/s | 0.879 labels/s |
| Median interval | 1.123 s | 1.051 s |
| Windows RSS peak | 173.2 MiB | 170.4 MiB |
| Windows CPU average | 8.6% of one core | 8.8% of one core |

The 4 ips runs were ~1.6× slower than 6 ips, while the theoretical ratio is
~1.49×. The app remains I/O-bound by the simulated printer.

## Cross-host path

A Windows 11 VM ran SLD, connected to SQL Server 2022 on AlmaLinux over TLS,
rendered the IT asset template and printed 1000 labels to a TCP virtual printer
on AlmaLinux.

| Metric | Result |
|---|---:|
| Records | 1000 |
| Duration | 96.5 s |
| Rate | 10.37 labels/s |
| Errors | 0 |
| Alma vprinter RSS | ~13 MB |

A Windows 10 22H2 x64 test also passed SQL/TLS (`encrypt=true`) and TCP ZPL
printing through the production dataset/print code.

## File data formats

| Format | Rows | Result |
|---|---:|---|
| CSV | 50 fixed assets | PASS |
| XLSX | 20 shipping orders | PASS |
| JSON | 10 products | PASS |
| TSV | integration test | PASS |
| SQLite | CMDB A7 | PASS |
| SQL Server | read-only stress set | PASS |

CSV and JSON support Unicode/Vietnamese. Excel reads the first worksheet.
Legacy `.xls` is not supported.

## Windows 10 22H2 x64

Tested:

- Windows 10 Pro 22H2, build 19045.6456, x64
- WebView2 Runtime 158.x
- App startup, templates, preview, UI, SQL/TLS and print backend
- No Smart App Control on Windows 10

Not separately tested:

- The Windows print dialog UI path
- Physical printer calibration/media sensors
- Physical scanner testing for UPC-E, GS1-128 and DataBar Limited

## Security posture

- SQL queries are read-only and executed in a transaction that is rolled back.
- SQL TLS is opt-in per saved connection.
- Saved SQL passwords are encrypted with a local vault.
- Integration API is disabled by default and bound to localhost unless the
  operator changes the bind address.
- API access uses a bearer token.
- Windows file association is installer-managed.

## Known limitations

- Physical 600 dpi printer calibration, media sensors and physical barcode
  scanner tests still need real hardware.
- Windows 11 Smart App Control may block unsigned public builds.
- Self-signed Windows signing is for testing/domain trust only.
- SQL query results are capped at 1000 rows.
- macOS is out of scope.
