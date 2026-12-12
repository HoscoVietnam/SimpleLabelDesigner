# SLD — Simple Label Designer

**Thiết kế và in nhãn mã nguồn mở cho Windows và Linux.**

[English](README.md) · [Tiếng Việt](README.vi.md)

![SLD — fixed asset label editor with sample data](docs/screenshots/hero-fixed-asset.webp)

SLD là công cụ thiết kế và in nhãn miễn phí, local-first, dành cho nhãn nhà máy,
kho, bán lẻ và văn phòng — từ máy in để bàn đến các dòng công nghiệp
Zebra/Honeywell.

Nguyên tắc: **SLD làm tốt việc thiết kế và in; dữ liệu do connector đưa vào.**
Template là JSON, printer profile cấu hình được, source công khai.

## Cấu trúc repo

```text
.
├── README.md / README.vi.md
├── LICENSE / NOTICE / LICENSES
├── dist/                 release notes và checksum
├── docs/                 hướng dẫn sử dụng, build, validation
├── docs/screenshots/     ảnh hero
└── src/                  Go, Wails, frontend, examples và build sources
```

Public repo chỉ chứa source và tài liệu dành cho người dùng. Tài liệu đặc tả nội
bộ được giữ ở repo private.

## Mô hình sản phẩm

- **SLD Desktop** — ứng dụng standalone cho Windows/Linux. Local-first; không
  cần server.
- **[SLD-Network](https://github.com/withcoresystem/SLD-Network)** — server
  Linux all-in-one tùy chọn cho thiết kế tập trung, lưu trữ, connector, RBAC và
  kiểm soát in tập trung.

Phần lớn người dùng nên bắt đầu với SLD Desktop. SLD-Network dành cho tổ chức
cần quản trị nhiều người dùng và vận hành tập trung.

## Có gì mới trong 1.2.0

- **Profile màu giao diện** — Teal, Ocean, Violet, Rose, Amber và Graphite
  trong **Settings → Appearance**. Lựa chọn được lưu theo từng máy.
- **Mặc định landscape** — tài liệu mới mở ở 150 × 100 mm, hướng ngang.
  Template cũ giữ orientation đã lưu.
- **Data format cho connector** — chuẩn bị text, số, ngày, boolean, field ghép
  và thay thế regex trước khi bind vào nhãn. Format lưu cùng connector và sửa
  trong panel SQL connector.

SLD Desktop 1.2.0 đã hoàn thiện tính năng. Các bản sau tập trung vào lỗi
nghiêm trọng, bảo mật và bảo trì, không bổ sung tính năng lớn.

## Tính năng

### Thiết kế

- Thiết kế WYSIWYG với text, rich text, ảnh, bảng, hình, đường, barcode và QR.
- Sáu profile màu; UI sáng với selection, ruler và canvas control theo theme.
- Xuất 203/300/600 dpi, hỗ trợ Unicode/tiếng Việt, Noto Sans nhúng, font hệ
  thống và fallback CJK.
- Khổ A4/A5/A6/A7/Letter, 4×6, 2×3…6×8 và khổ tùy chỉnh.
- Portrait/landscape, margin, cột/dòng, khoảng cách, page preview và in multi-up.
- Layer/group, undo/redo, autosave và crash recovery.
- Select và Hand tool; pan bằng chuột giữa; marquee và multi-select; snap 0.5 mm,
  align, nudge, copy/paste, rotate và flip.
- Table editor với quick alignment, chỉnh cột/dòng và Fit rows.
- Metadata tài liệu, cảnh báo validation, code/lot generator và token
  serial/date/time.

### Barcode

- Code 128, GS1-128, Code 39, Code 93, EAN-13, EAN-8, UPC-A, UPC-E, ITF,
  ITF-14, Codabar, GS1 DataBar và GS1 DataBar Limited.
- QR Code, Data Matrix, PDF417 và Aztec.
- Tối ưu cho scanner: Code 39 không thêm checksum tùy chọn, Codabar tự thêm
  A–D nếu thiếu, UPC-E vẫn là symbol UPC-E 8 số.
- Help có hướng dẫn cấu hình scanner cho check digit, UPC-E expansion và
  symbology identifier.

### Dữ liệu và in

- Bind dữ liệu `{{field}}` trong text, rich text, barcode và ô bảng.
- Import CSV/TSV/JSON/XLSX; truy vấn read-only SQLite và SQL Server với mật
  khẩu mã hóa và TLS tùy chọn.
- Data format cho connector: text, số, ngày, boolean, thay thế regex và field
  ghép. Format chạy trước khi bind template; bộ lọc seen-row và watermark vẫn
  dùng giá trị gốc của row.
- Automation theo dõi thư mục và poll SQL, giữ seen-row/watermark.
- In qua TCP 9100, Windows spooler, Linux USB hoặc file test.
- In hàng loạt, lịch sử in, cảnh báo trùng nhãn và hủy phần còn lại.
- Custom printer profile với nhiều máy in, khổ giấy, calibration và ZPL/TSPL
  native hoặc raster fallback.
- Print job idempotent cho ERP/CLI retry an toàn.

### Automation và tích hợp

- Local Integration API, mặc định tắt, bảo vệ bằng bearer token.
- Endpoint print đơn lẻ và batch với idempotency key.
- `sld-cli` headless cho in production, export, validate, xem printer và quản
  lý template.
- Windows service `SLDService` và tray hiển thị trạng thái cho bản cài
  all-users.

### Template và export

- Template library với thumbnail, tìm kiếm, ID ổn định và thư mục cấu hình
  dùng chung cho GUI, CLI và Windows service.
- Metadata template, tag và document information.
- Import ZPL/EPL/TSPL thành object có thể sửa.
- Export `.sld`, PNG, JPEG, SVG và vector PDF.
- Export record hiện tại, một khoảng record hoặc toàn bộ record.
- Multi-record PDF hoặc ZIP của PNG/SVG/JPEG; tên ZIP có cả range và format,
  ví dụ `shipping-label-4x6-all-svg.zip` hoặc
  `shipping-label-4x6-1-10-svg.zip`.

## Bắt đầu nhanh

### Windows

Tải installer từ
[GitHub Releases](https://github.com/withcoresystem/SimpleLabelDesigner/releases).
Một installer hỗ trợ cả hai scope:

- **Only me** (mặc định) — `%LOCALAPPDATA%\Programs\Simple Label Designer`.
  Không cần quyền admin. GUI, CLI và tray chạy theo user hiện tại; không có
  Windows service.
- **All users** — `%ProgramFiles%\Simple Label Designer`. Windows chỉ hỏi quyền
  admin sau khi bạn chọn mục này. Cài service `SLDService`, template dùng chung
  và tray startup cho mọi user.

Nên restart khi installer gợi ý để tray và service nhận startup entry mới. Đã
test Windows 10 22H2 x64 và Windows 11 x64; cần WebView2 Runtime và installer
sẽ xử lý phần này.

### Linux

```bash
chmod +x SLD-1.2.0-linux-x64.AppImage
./SLD-1.2.0-linux-x64.AppImage
# nếu máy thiếu FUSE:
./SLD-1.2.0-linux-x64.AppImage --appimage-extract-and-run
```

AppImage bundle GTK3, WebKitGTK 4.0 và helper processes. Máy host không cần cài
WebKit development packages. Cần glibc 2.34+. Mặc định dùng XWayland; đặt
`SLD_USE_WAYLAND=1` để test native Wayland.

Bản phát hành có kèm `SHA256SUMS`; hãy kiểm tra AppImage và bộ cài Windows
trước khi chạy.

### Nhãn đầu tiên

1. Mở template trong `src/examples/` hoặc tạo nhãn trống.
2. Mở **Data → Import CSV / JSON / Excel** và chọn dataset mẫu.
3. Chọn một record và bấm **Use selected record**.
4. Chỉnh layout rồi bấm **Print**.

Xem [hướng dẫn sử dụng](docs/manual.md) để biết đầy đủ quy trình.

## Headless CLI

`sld-cli` dùng cùng template, dataset, render và print engine với desktop app:

```bash
sld-cli print \
  --template src/examples/shipping-label-4x6/shipping-label-4x6.sld \
  --data src/examples/shipping-label-4x6/shipping-orders.xlsx \
  --printer zebra-zpl-203 \
  --index 1
```

Dùng `--all` cho mọi record, `--address` để override địa chỉ máy in, `--dry-run`
để render mà không gửi, `--idempotency-key` cho ERP retry an toàn và `--log` để
ghi batch log dạng JSON-lines. Installer Windows thêm `bin` vào `PATH`; bản
Linux đặt CLI cạnh GUI binary.

```bash
sld-cli export \
  --template src/examples/shipping-label-4x6/shipping-label-4x6.sld \
  --data src/examples/shipping-label-4x6/shipping-orders.xlsx \
  --format svg --output label.svg --index 1
```

## Template mẫu

Tất cả ví dụ nằm trong `src/examples/`:

| Ví dụ | Kích thước | Dữ liệu | Số record |
|---|---|---|---:|
| IT asset A7 / CMDB | 74 × 105 mm | SQLite / JSON | 4 |
| Fixed asset tag | 152.4 × 101.6 mm, 4×6 landscape | CSV | 50 |
| Shipping label | 101.6 × 152.4 mm, 4×6 portrait | XLSX | 20 |
| Product label | 101.6 × 152.4 mm, 4×6 portrait | JSON | 10 |

## Build và test

Yêu cầu: Go 1.26+, Node.js 22+, Wails v2.17.x, NSIS cho installer Windows và
GTK3/WebKitGTK development packages cho build Linux.

```bash
cd src

node scripts/build-tokens.mjs
cd frontend && npm ci && cd ..

# Lần build đầu sinh frontend/wailsjs và frontend/dist.
wails build -clean

cd frontend && npm run check && cd ..
go test ./...
go vet ./...
```

Cross-build Windows và installer duy nhất:

```bash
cd src
make build-installer-windows
```

AppImage Linux:

```bash
cd src
make build-appimage
```

Xem [docs/build.md](docs/build.md) để biết chi tiết và output path.

## Tài liệu

- [Hướng dẫn sử dụng](docs/manual.md)
- [Build & test](docs/build.md)
- [Validation summary](docs/validation.md)
- [Release notes 1.2.0](dist/RELEASE_NOTES.md)
- [SLD-Network server](https://github.com/withcoresystem/SLD-Network)
- [License](LICENSE)
- [Third-party notices](THIRD_PARTY_NOTICES.md)
- [Trademark policy](TRADEMARKS.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)

## License

Code theo **GPL-3.0-or-later**. Tài liệu dùng CC BY 4.0; examples/templates dùng
CC BY 4.0; sample data dùng CC0; font dùng SIL OFL 1.1.

Không CLA, không dual license, không open-core feature gate và không có code
proprietary trong repo này.

## Trạng thái và giới hạn

- Đã test Windows 11 và Windows 10 22H2 x64.
- AppImage Linux đã test trên Fedora, AlmaLinux, openSUSE và Debian.
- Build Windows chưa ký có thể bị Smart App Control trên Windows 11 chặn;
  Windows 10 không có SAC nhưng SmartScreen/AppLocker/WDAC vẫn có thể áp dụng.
- Calibration máy in, cảm biến media và driver riêng của hãng vẫn cần test trên
  thiết bị thật.
- Kết quả truy vấn SQL giới hạn 1000 row.
- 1.2.0 đã hoàn thiện tính năng; bảo trì tập trung vào lỗi nghiêm trọng.
- macOS ngoài phạm vi.
