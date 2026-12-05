# Validation summary

This is a public summary of SLD 1.0 validation. Hostnames, internal addresses
and credentials are intentionally omitted. Detailed engineering logs remain in
the private repository.

## Scope

Validated areas:

- Linux distribution compatibility
- Windows 10 22H2 x64 and Windows 11 x64
- 1000-label batch printing
- Throttled 6 ips and 4 ips printer simulation
- Windows → Linux SQL/TLS and TCP print path
- CSV, TSV, JSON, XLSX and SQLite data flows
- Authored template rendering
- Windows NSIS installer installation/uninstallation

## Linux distribution matrix

| Distribution | Method | Result |
|---|---|---|
| Fedora Linux 45 | AppImage | PASS |
| AlmaLinux 9.9 | native Wails + AppImage | PASS |
| AlmaLinux 10.3 | AppImage | PASS |
| openSUSE Leap 16.1 | AppImage | PASS |
| Debian GNU/Linux 13 | AppImage | PASS |

The AppImage bundles GTK3, WebKitGTK and helper processes. It was launched
without installing WebKit development packages on the host.

## 1000-label stress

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

A Windows 11 VM ran SLD, connected to SQL Server 2022 on AlmaLinux 9.9 over
TLS, rendered the IT asset template and printed 1000 labels to a TCP virtual
printer on AlmaLinux.

| Metric | Result |
|---|---:|
| Records | 1000 |
| Duration | 96.5 s |
| Rate | 10.37 labels/s |
| Errors | 0 |
| Alma vprinter RSS | ~13 MB |

A Windows 10 22H2 x64 test also passed SQL/TLS (`encrypt=true`) and TCP ZPL
printing through the production dataset/print code.

## Data formats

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

## Windows installer

- NSIS per-user and machine-scope installers built from Linux
- Per-user installs to `%LOCALAPPDATA%\Programs\Simple Label Designer` without
  administrator rights
- Machine installs to `%ProgramFiles%\CORESYSTEM VN\Simple Label Designer` with
  administrator/UAC
- Both create Start Menu/Desktop shortcuts and the `.sld` association
- Install and uninstall completed with exit code 0
- Uninstall removes shortcuts, install directory, uninstall entry and
  association
- User data in `%APPDATA%\SLD` is preserved
- Machine installer verified on Windows 10 22H2 x64 on 2026-12-05: install and
  uninstall exit 0, all-users shortcuts, HKLM uninstall entry and association
  created and removed, `%APPDATA%\SLD` preserved
- Per-user installer carries a self-signed Authenticode test signature; machine
  installer is unsigned. Neither is a public-trust signature.

## Security posture

- SQL queries are read-only and executed in a transaction that is rolled back.
- SQL TLS is opt-in per saved connection.
- Saved SQL passwords are encrypted with a local vault.
- Integration API is disabled by default and bound to localhost.
- API access uses a bearer token.
- Windows file association is installer-managed.

## Known limitations

- Physical printer calibration and media sensors need real-hardware testing.
- Windows 11 Smart App Control may block unsigned public builds.
- Self-signed Windows signing is for testing/domain trust only.
- SQL query results are capped at 1000 rows.
- macOS is out of scope.
