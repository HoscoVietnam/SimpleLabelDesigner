# Build assets

SLD builds for **Windows** and **Linux** only. macOS build assets are intentionally
not kept in this repository.

- `appicon.png` — source icon used by Wails/AppImage.
- `windows/` — Windows icon, manifest and installer assets.
- `bin/` — generated build output (ignored by git).

Build commands are in `docs/build.md`; release packaging is in
`scripts/build-appimage.sh`.
