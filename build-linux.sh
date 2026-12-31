#!/bin/sh
set -eu
cd "$(dirname "$0")"
# The same strict channel suffix is used for the linked launcher and its archive.
SINTET_LINUX_RELEASE_SUFFIX=${SINTET_LINUX_RELEASE_SUFFIX--alpha10}
case "$SINTET_LINUX_RELEASE_SUFFIX" in
    -alpha*) release_serial=${SINTET_LINUX_RELEASE_SUFFIX#-alpha} ;;
    -test*) release_serial=${SINTET_LINUX_RELEASE_SUFFIX#-test} ;;
    *) echo "Invalid SINTET_LINUX_RELEASE_SUFFIX (expected -alphaN or -testN)." >&2; exit 1 ;;
esac
case "$release_serial" in
    ''|0*|*[!0-9]*) echo "Invalid Linux release serial." >&2; exit 1 ;;
esac
if [ "${#release_serial}" -gt 9 ]; then
    echo "Invalid Linux release serial." >&2; exit 1
fi
export SINTET_LINUX_RELEASE_SUFFIX
if [ "$(uname -sm)" != "Linux x86_64" ]; then
    echo "Run this script on Linux x86_64." >&2
    exit 1
fi
pkg-config --exists gtk+-3.0 webkit2gtk-4.1 glfw3 epoxy cairo gio-2.0 gdk-pixbuf-2.0 || {
    echo "Install GTK 3, WebKitGTK 4.1, GLFW 3, libepoxy and Cairo development files." >&2
    exit 1
}
export GOOS=linux GOARCH=amd64 CGO_ENABLED=1
mkdir -p build
c++ -std=c++17 -pthread -Inative -Inative/vendor/imgui -shared -fPIC -O2 -Wl,-z,defs -Wl,-rpath,'$ORIGIN' -o build/libsintet-glfw.so \
    native/render.cpp native/social.cpp native/widgets.cpp native/linux/services.cpp \
    native/vendor/imgui/imgui.cpp native/vendor/imgui/imgui_draw.cpp \
    native/vendor/imgui/imgui_tables.cpp native/vendor/imgui/imgui_widgets.cpp \
    native/vendor/imgui/backends/imgui_impl_opengl3.cpp $(pkg-config --cflags --libs glfw3 epoxy cairo gio-2.0 gdk-pixbuf-2.0) -ldl -lm
go build -tags production,webkit2_41 -trimpath -ldflags "-s -w -X main.linuxReleaseSuffix=$SINTET_LINUX_RELEASE_SUFFIX" -o build/sintet .
# Receipt binds packaging to this exact linked binary and chosen suffix.
python3 -c 'import hashlib,json,sys; from pathlib import Path; binary=Path(sys.argv[2]); receipt=Path(sys.argv[3]); tmp=receipt.with_suffix(".tmp"); tmp.write_text(json.dumps({"suffix":sys.argv[1],"sha256":hashlib.sha256(binary.read_bytes()).hexdigest()})+"\n",encoding="ascii"); tmp.replace(receipt)' "$SINTET_LINUX_RELEASE_SUFFIX" build/sintet build/.sintet-linux-build-receipt.json
c++ -std=c++17 -O2 native/linux/preview_host.cpp -Lbuild -Wl,-rpath,'$ORIGIN' -l:libsintet-glfw.so -o build/sintet-overlay-preview
strip --strip-unneeded build/libsintet-glfw.so build/sintet-overlay-preview
python3 packaging/linux/package.py
