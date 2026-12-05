# Third-party notices

SLD is built with open-source software. This file is a summary; the full
license text for each component is distributed with that component or at its
upstream repository.

## Runtime Go modules

The application uses Go modules under MIT, BSD-2/BSD-3, Apache-2.0 and
FreeType License terms. Key components include:

- Wails v2 — MIT
- fogleman/gg — MIT
- golang/freetype — FreeType License (selected option; GPLv2+ alternative is not used)
- boombuler/barcode — MIT
- xuri/excelize — BSD-3-Clause
- microsoft/go-mssqldb — BSD-3-Clause
- modernc.org/sqlite — BSD-3-Clause, with SQLite public-domain and third-party notices
- zalando/go-keyring and danieljoos/wincred — BSD-2/MIT
- golang.org/x/* — BSD-3-Clause

The exact module versions are in `go.mod` / `go.sum`.

## Frontend

The frontend uses packages under MIT, BSD-3-Clause, ISC, Apache-2.0 and
OFL-1.1, including Svelte, Vite, Konva, Quill, Marked, Lucide and the Inter
font. Exact versions are in `frontend/package-lock.json`.

## Fonts

- Noto Sans / Noto Sans KR — SIL Open Font License 1.1.
  License: `LICENSES/Noto-OFL.txt` and `pkg/render/assets/fonts/OFL.txt`.
- Inter — SIL Open Font License 1.1.
  License: `LICENSES/Inter-OFL.txt`.

## AppImage / Linux

The AppImage bundles GTK3 and WebKitGTK components under LGPL terms. Their
licenses and source/relink information are available from the respective
upstream projects and from the AppImage release source bundle.

## Windows / WebView2

Windows builds use the Microsoft Edge WebView2 Runtime. WebView2 is a
Microsoft component governed by Microsoft’s terms; it is installed through
the Microsoft bootstrapper and is not relicensed by SLD.

## NSIS

Windows installers are produced with NSIS (zlib/libpng license). NSIS is a
build tool and is not part of the SLD runtime.

## Reporting

If you believe a notice is missing or incorrect, contact
support@coresystem.vn.
