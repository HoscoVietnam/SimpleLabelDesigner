# SLD — Simple Label Designer

**Thiết kế và in nhãn mã nguồn mở cho Windows và Linux.**

[English](README.md) · [Tiếng Việt](README.vi.md)

![SLD — fixed asset label editor with sample data](docs/screenshots/hero-fixed-asset.webp)

SLD là công cụ thiết kế và in nhãn miễn phí, local-first, dành cho nhãn nhà máy,
kho, bán lẻ và văn phòng — từ máy in để bàn đến các dòng công nghiệp
Zebra/Honeywell.

## Cấu trúc repo

```text
.
├── README.md / README.vi.md
├── LICENSE / NOTICE / LICENSES
├── dist/                 release notes và checksum
├── docs/                 hướng dẫn sử dụng, build, validation
├── docs/screenshots/     ảnh hero
└── src/                  Go, Wails, frontend và build source
```

Public repo chỉ chứa source và tài liệu dành cho người dùng. Tài liệu đặc tả nội
bộ được giữ ở repo private.

## Có gì mới trong 1.1.0

- Template library với thumbnail, tìm kiếm, ID ổn định và thư mục cấu hình
  dùng chung cho GUI, CLI và Windows service.
- Thêm mã 1D: UPC-E, GS1-128, GS1 DataBar và GS1 DataBar Limited.
- Export theo **current record**, **record range** (ví dụ 1–10) hoặc **all
  records**; tên ZIP batch có cả range và format.
- Windows service headless và system tray companion.
- CLI cho print, export, validate, printers và templates.
- Custom printer profile với ZPL/TSPL native hoặc raster fallback.
- Cải thiện table editor, Select/Hand tool và pan bằng chuột giữa.
- Một installer Windows duy nhất, hỏi cài per-user hay all-users và chỉ xin
  quyền admin khi chọn all-users.
- Code 39 không còn thêm checksum tùy chọn, dữ liệu quét khớp với dữ liệu nhập.

## Mô hình sản phẩm

- **SLD** — desktop app standalone cho Windows và Linux, local-first.
- **SLD-Network** — AIO server Linux tùy chọn cho thiết kế tập trung, lưu trữ,
  connector, RBAC và kiểm soát in.

## Tính năng

### Thiết kế

- Thiết kế WYSIWYG với text, rich text, ảnh, bảng, hình, đường, barcode và QR.
- Xuất 203/300/600 dpi, hỗ trợ Unicode/tiếng Việt, font Noto Sans và font hệ
  thống.
- Khổ nhãn A4/A5/A6/A7/Letter, 4×6, 2×3…6×8 và khổ tùy chỉnh.
- Portrait/landscape, margin, cột/dòng, khoảng cách, page preview, in multi-up.
- Layer/group, undo/redo, autosave và crash recovery.
- Select và Hand tool; giữ chuột giữa để pan ở mọi tool.
- Table editor với quick alignment, chỉnh cột/dòng và Fit rows.

### Barcode

- Code 128, GS1-128, Code 39, Code 93, EAN-13, EAN-8, UPC-A, UPC-E, ITF,
  ITF-14, Codabar, GS1 DataBar và GS1 DataBar Limited.
- QR Code, Data Matrix, PDF417 và Aztec.
- Tối ưu cho scanner: Code 39 không thêm checksum, Codabar tự thêm A–D nếu
  thiếu, UPC-E vẫn là symbol UPC-E 8 số.
- Help có hướng dẫn cấu hình scanner cho check digit, UPC-E expansion và
  symbology identifier.

### Dữ liệu và in

- Bind dữ liệu `{{field}}` trong text, rich text, barcode và ô bảng.
- Import CSV/TSV/JSON/XLSX; truy vấn read-only SQLite và SQL Server.
- In qua TCP 9100, Windows spooler, Linux USB hoặc file test.
- In hàng loạt, lịch sử in, cảnh báo trùng nhãn, hủy phần còn lại.
- Custom printer profile với nhiều máy in và khổ giấy.
- Protocol: ZPL native, TSPL native và raster fallback.

### Automation và tích hợp

- Automation theo dõi thư mục và poll SQL, giữ seen/watermark.
- Local Integration API, mặc định tắt, bảo vệ bằng bearer token.
- Endpoint print/batch với idempotency key.
- CLI headless cho in, export và validate.
- Windows service `SLDService` và tray hiển thị trạng thái.

### Template và export

- Metadata template, tag, ID ổn định và template library có tìm kiếm.
- Import ZPL/EPL/TSPL thành object có thể sửa.
- Export `.sld`, PNG, JPEG, SVG và vector PDF.
- Multi-record PDF hoặc ZIP của PNG/SVG/JPEG.
- Tên ZIP mặc định tránh trùng, ví dụ
  `shipping-label-4x6-all-svg.zip` hoặc `shipping-label-4x6-1-10-svg.zip`.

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
chmod +x SLD-1.1.0-linux-x64.AppImage
./SLD-1.1.0-linux-x64.AppImage
# nếu máy thiếu FUSE:
./SLD-1.1.0-linux-x64.AppImage --appimage-extract-and-run
```

AppImage bundle GTK3, WebKitGTK 4.0 và helper processes. Máy host không cần cài
WebKit development packages. Cần glibc 2.34+.

### Nhãn đầu tiên

1. Mở template trong `src/examples/` hoặc tạo nhãn trống.
2. Mở **Data → Import CSV / JSON / Excel** và chọn dataset mẫu.
3. Chọn một record và bấm **Use selected record**.
4. Chỉnh layout rồi bấm **Print**.

Xem [hướng dẫn sử dụng](docs/manual.md) để biết đầy đủ quy trình.

## Template mẫu

Tất cả ví dụ nằm trong `src/examples/`:

| Ví dụ | Kích thước | Dữ liệu | Số record |
|---|---|---|---:|
| IT asset A7 / CMDB | 74 × 105 mm | SQLite / JSON | 4 |
| Fixed asset tag | 152.4 × 101.6 mm, 4×6 landscape | CSV | 50 |
| Shipping label | 101.6 × 152.4 mm, 4×6 portrait | XLSX | 20 |
| Product label | 101.6 × 152.4 mm, 4×6 portrait | JSON | 10 |

## Build và test

Yêu cầu: Go 1.26+, Node.js 22+, Wails v2.17.x, NSIS cho installer Windows, và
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
- [Release notes 1.1.0](dist/RELEASE_NOTES.md)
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
- Calibration máy in 600 dpi, cảm biến media và test scanner vật lý cho các
  symbology mới vẫn cần thiết bị thật.
- macOS ngoài phạm vi.
