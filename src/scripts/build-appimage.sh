#!/bin/bash
# Build a self-contained x86_64 AppImage on a GTK3/WebKitGTK 4.0 build host.
#
# Tested on AlmaLinux 9.9 with Wails v2. The AppImage bundles GTK, WebKitGTK
# and the WebKit helper processes; WebKitGTK's compiled-in helper path is
# patched to /tmp/sld-wk4, which AppRun symlinks into the mounted AppDir.
#
# Usage: ./scripts/build-appimage.sh
# Output: dist/SLD-<version>-linux-x64.AppImage
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TOOLS="${SLD_APPIMAGE_TOOLS:-$HOME/appimage-tools}"
cd "$ROOT"

if [ ! -x build/bin/sld ]; then
  echo "build/bin/sld not found; run 'wails build' first" >&2
  exit 1
fi

VERSION="$(python3 -c 'import json; print(json.load(open("wails.json"))["info"]["productVersion"])')"
APPIMAGE="dist/SLD-${VERSION}-linux-x64.AppImage"

mkdir -p "$TOOLS" dist
cd "$TOOLS"
[ -f linuxdeploy-x86_64.AppImage ] || curl -L --max-time 120 -sS -o linuxdeploy-x86_64.AppImage \
  https://github.com/linuxdeploy/linuxdeploy/releases/download/continuous/linuxdeploy-x86_64.AppImage
[ -f appimagetool-x86_64.AppImage ] || curl -L --max-time 120 -sS -o appimagetool-x86_64.AppImage \
  https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage
[ -f linuxdeploy-plugin-gtk.sh ] || curl -L --max-time 60 -sS -o linuxdeploy-plugin-gtk.sh \
  https://raw.githubusercontent.com/linuxdeploy/linuxdeploy-plugin-gtk/master/linuxdeploy-plugin-gtk.sh
chmod +x linuxdeploy-x86_64.AppImage appimagetool-x86_64.AppImage linuxdeploy-plugin-gtk.sh
ln -sf linuxdeploy-x86_64.AppImage linuxdeploy
ln -sf appimagetool-x86_64.AppImage appimagetool
ln -sf linuxdeploy-plugin-gtk.sh linuxdeploy-plugin-gtk

cd "$ROOT"
rm -rf AppDir "$APPIMAGE"
mkdir -p AppDir/usr/bin
cp build/bin/sld AppDir/usr/bin/sld
cp build/appicon.png sld.png
cat > SLD.desktop <<'DESKTOP'
[Desktop Entry]
Type=Application
Name=Simple Label Designer
Comment=Design and print labels
Exec=sld
Icon=sld
Categories=Graphics;Office;
Terminal=false
DESKTOP

export PATH="$TOOLS:$PATH"
export APPIMAGE_EXTRACT_AND_RUN=1
linuxdeploy --appdir AppDir --plugin gtk \
  --executable AppDir/usr/bin/sld \
  --desktop-file SLD.desktop \
  --icon-file sld.png

# WebKit helper processes and injected bundle.
mkdir -p AppDir/usr/libexec AppDir/usr/lib/webkit2gtk-4.0
cp -a /usr/libexec/webkit2gtk-4.0 AppDir/usr/libexec/
cp -a /usr/lib64/webkit2gtk-4.0/injected-bundle AppDir/usr/lib/webkit2gtk-4.0/

# Keep GIO modules in sync with bundled GLib; drop gvfs modules that need a
# non-standard libgvfscommon path and are not used by SLD.
mkdir -p AppDir/usr/lib/gio
cp -a /usr/lib64/gio/modules AppDir/usr/lib/gio/modules
rm -f AppDir/usr/lib/gio/modules/libgvfsdbus.so \
      AppDir/usr/lib/gio/modules/libgioremote-volume-monitor.so
grep -v -E 'libgvfsdbus|libgioremote-volume-monitor' \
  /usr/lib64/gio/modules/giomodule.cache > AppDir/usr/lib/gio/modules/giomodule.cache
cp -a /usr/lib64/libdconf.so.1* AppDir/usr/lib/ 2>/dev/null || true

# Example templates and datasets shipped with the AppImage.
rm -rf AppDir/usr/share/sld/examples
mkdir -p AppDir/usr/share/sld/examples
cp -a examples/. AppDir/usr/share/sld/examples/

# WebKitGTK release builds bake the helper directory into libwebkit2gtk and
# ignore WEBKIT_EXEC_PATH. Replace that string in place (same length rule).
python3 - <<'PY'
old = b'/usr/libexec/webkit2gtk-4.0'
new = b'/tmp/sld-wk4'
path = 'AppDir/usr/lib/libwebkit2gtk-4.0.so.37'
blob = bytearray(open(path, 'rb').read())
hits = blob.count(old)
if hits == 0 or len(new) > len(old):
    raise SystemExit('cannot relocate WebKit helper path')
blob = blob.replace(old, new + b'\0' * (len(old) - len(new)))
open(path, 'wb').write(blob)
print('patched', hits, 'WebKit helper path(s)')
PY

cat > AppDir/AppRun <<'APPRUN'
#!/bin/bash
set -e
HERE="$(dirname "$(readlink -f "$0")")"
export LD_LIBRARY_PATH="$HERE/usr/lib:${LD_LIBRARY_PATH:-}"
export XDG_DATA_DIRS="$HERE/usr/share:${XDG_DATA_DIRS:-/usr/local/share:/usr/share}"
export GSETTINGS_SCHEMA_DIR="$HERE/usr/share/glib-2.0/schemas"
export GIO_MODULE_DIR="$HERE/usr/lib/gio/modules"
[ -f "$HERE/usr/lib/gdk-pixbuf-2.0/2.10.0/loaders.cache" ] && export GDK_PIXBUF_MODULE_FILE="$HERE/usr/lib/gdk-pixbuf-2.0/2.10.0/loaders.cache"
[ -f "$HERE/usr/lib/gtk-3.0/3.0.0/immodules.cache" ] && export GTK_IM_MODULE_FILE="$HERE/usr/lib/gtk-3.0/3.0.0/immodules.cache"
export WEBKIT_INJECTED_BUNDLE_PATH="$HERE/usr/lib/webkit2gtk-4.0/injected-bundle"
export WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1
export WEBKIT_DISABLE_COMPOSITING_MODE="${WEBKIT_DISABLE_COMPOSITING_MODE:-1}"

# Native Wayland + WebKitGTK can deliver pointer coordinates with a vertical
# offset (CSD/frame), which makes canvas objects hard to select. Use XWayland
# by default when it is available; set SLD_USE_WAYLAND=1 to force native
# Wayland for testing.
if [ -n "${WAYLAND_DISPLAY:-}" ] && [ -n "${DISPLAY:-}" ] && [ "${SLD_USE_WAYLAND:-0}" != "1" ]; then
  export GDK_BACKEND=x11
fi

WK_LINK="/tmp/sld-wk4"
if [ -L "$WK_LINK" ] || [ -e "$WK_LINK" ]; then
  rm -f "$WK_LINK" 2>/dev/null || true
fi
ln -sfn "$HERE/usr/libexec/webkit2gtk-4.0" "$WK_LINK"

exec "$HERE/usr/bin/sld" "$@"
APPRUN
chmod +x AppDir/AppRun

ARCH=x86_64 appimagetool --no-appstream AppDir "$APPIMAGE"

# Keep the release folder self-contained alongside the AppImage.
rm -rf dist/examples
cp -a examples dist/examples
sha256sum "$APPIMAGE"
