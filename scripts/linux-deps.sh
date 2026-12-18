#!/bin/sh
# Unpack Ubuntu/Debian development files without installing system packages.
set -eu
mkdir -p .deps/linux/packages .deps/linux/lib
cd .deps/linux

(
    cd packages
    apt-get download libgl-dev libglx-dev libx11-dev libxcursor-dev libxext-dev \
        libxfixes-dev libxi-dev libxinerama-dev libxrandr-dev libxrender-dev \
        libxxf86vm-dev x11proto-dev
)
for package in packages/*.deb; do
    dpkg-deb -x "$package" .
done

# GLFW links with unversioned names. Point them at the desktop's installed
# runtime libraries, which can differ in patch version from the dev packages.
for name in libX11.so.6 libXrandr.so.2 libXxf86vm.so.1 libXi.so.6 libXcursor.so.1 libXinerama.so.1; do
    path=$(cc -print-file-name="$name")
    if [ ! -f "$path" ]; then
        echo "Missing desktop runtime library: $name" >&2
        exit 1
    fi
    ln -sfn "$(realpath -s "$path")" "lib/${name%.*}"
done
