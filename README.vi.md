# SLD — Simple Label Designer

**Thiết kế và in nhãn mã nguồn mở cho Windows và Linux.**

[English](README.md) · [Tiếng Việt](README.vi.md)

![SLD — fixed asset label editor with sample data](docs/screenshots/hero-fixed-asset.png)

SLD là công cụ thiết kế và in nhãn miễn phí, local-first, dành cho nhãn nhà máy,
kho, bán lẻ và văn phòng — từ máy in để bàn đến các dòng công nghiệp
Zebra/Honeywell.

## Cấu trúc repo

```text
.
├── README.md / README.vi.md
├── LICENSE / NOTICE / LICENSES
├── docs/                 user manual, build guide, validation summary
├── docs/screenshots/     hero screenshot
└── src/                  Go, Wails, frontend và build source
```

Public repo chỉ chứa source và tài liệu dành cho người dùng. Tài liệu đặc tả nội
bộ được giữ ở repo private.

## Mô hình sản phẩm

- **SLD** — desktop app standalone cho Windows và Linux, local-first.
- **SLD-Network** — AIO server Linux tùy chọn cho thiết kế tập trung, lưu trữ,
  connector, RBAC và kiểm soát in.

## Tính năng

- Thiết kế WYSIWYG với object, rich text, ảnh, bảng, hình, đường, barcode và QR.
- Xuất 203/300 dpi, hỗ trợ Unicode/tiếng Việt, font Noto Sans và font hệ thống.
- Khổ nhãn A4/A5/A6/A7/Letter, 4×6, 2×3…6×8 và khổ tùy chỉnh.
- Portrait/landscape, margin, cột/dòng, khoảng cách, page preview, in multi-up.
- Bind dữ liệu `{{field}}` trong text, rich text, barcode và ô bảng.
- Import CSV/TSV/JSON/XLSX; truy vấn read-only SQLite và SQL Server.
- In qua TCP 9100, Windows spooler, Linux USB hoặc file test.
- In hàng loạt, lịch sử in, cảnh báo trùng nhãn, hủy phần còn lại.
- Automation theo dõi thư mục và poll SQL.
- Local Integration API, mặc định tắt, bảo vệ bằng bearer token.
- Metadata template, layer/group, undo/redo, autosave và crash recovery.
- Import ZPL/EPL/TSPL thành object có thể sửa.
- Export `.sld`, PNG, JPEG và PDF.

## Bắt đầu nhanh

### Windows

Tải installer hoặc ZIP từ
[GitHub Releases](https://github.com/withcoresystem/SimpleLabelDesigner/releases).
Installer per-user không cần quyền administrator. Đã test Windows 10 22H2 x64
và Windows 11 x64; cần WebView2 Runtime và installer sẽ xử lý phần này.

### Linux

```bash
chmod +x SLD-x86_64.AppImage
./SLD-x86_64.AppImage
# nếu máy thiếu FUSE:
./SLD-x86_64.AppImage --appimage-extract-and-run
```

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

Yêu cầu: Go 1.26+, Node.js 22+, Wails v2.17.x, và GTK3/WebKitGTK development
packages cho build Linux.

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

Cross-build Windows từ Linux:

```bash
cd src
wails build -platform windows/amd64 -skipbindings
```

AppImage Linux:

```bash
cd src
bash scripts/build-appimage.sh
```

Xem [docs/build.md](docs/build.md) để biết chi tiết.

## Tài liệu

- [Hướng dẫn sử dụng](docs/manual.md)
- [Build & test](docs/build.md)
- [Validation summary](docs/validation.md)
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
- Calibration máy in thật, cảm biến media và driver riêng của hãng vẫn cần test
  trên thiết bị thực.
- macOS ngoài phạm vi.
