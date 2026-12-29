#!/bin/bash
# A local-only, dynamically linked FFmpeg with software AV1 via dav1d.
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="$PWD/build/tools/bin:$PATH"
root=$PWD
deps=$PWD/build/deps
arch=$1
base=$deps/$arch
jobs=${JOBS:-6}
mkdir -p "$base/shared" "$base/decoder/lib"
cd "$base"
asm=false
suffix=
case "$arch" in
 arm64|x86_64)
  system=darwin
  export MACOSX_DEPLOYMENT_TARGET=13.0
  cpu=$arch
  if [[ $arch == arm64 ]]; then cpu=aarch64; asm=true; fi
  cc="clang -arch $arch"
  mesoncc="'clang', '-arch', '$arch'"
  ar=ar; strip=strip
  platform=(--arch="$cpu" --target-os=darwin --install-name-dir=@rpath
            --extra-ldexeflags=-Wl,-rpath,@executable_path/../Frameworks
            --extra-ldflags=-Wl,-dead_strip --enable-zlib);;
 windows)
  export PATH="$deps/tools/llvm-mingw-20261215-ucrt-macos-universal/bin:$PATH"
  system=windows
  cpu=x86_64
  host=x86_64-w64-mingw32
  cc=$host-clang
  mesoncc="'$cc'"
  ar=$host-ar; strip=$host-strip
  platform=(--arch=x86_64 --target-os=mingw32 --cross-prefix="$host-")
  # Reuse the pinned zlib built with OpenCV on Windows.
  cp cv/3rdparty/lib/libzlib.a decoder/lib/libz.a
  platform+=(--enable-zlib --extra-cflags="-I../cv/3rdparty/zlib -I../../opencv-4.13.0/3rdparty/zlib" --extra-ldflags=-L../decoder/lib)
  suffix=.exe;;
 *) echo "Usage: $0 arm64|x86_64|windows" >&2; exit 2;;
esac
cat > cross.ini <<CROSS
[binaries]
c = [$mesoncc]
ar = '$ar'
strip = '$strip'
[host_machine]
system = '$system'
cpu_family = '$cpu'
cpu = '$cpu'
endian = 'little'
CROSS
if [[ $system == windows ]]; then
 sed -i '' "/^ar =/a\\
windres = '$host-windres'
" cross.ini
fi
if [[ ! -f dav1d/build.ninja ]]; then
 meson setup dav1d ../dav1d-1.5.2 --cross-file cross.ini --prefix="$base/decoder" --libdir=lib \
   --buildtype=release --default-library=static -Denable_tools=false -Denable_tests=false -Denable_asm="$asm" \
   -Dc_args="-ffile-prefix-map=$root=."
fi
ninja -C dav1d -j "$jobs" install
export PKG_CONFIG_PATH="$base/decoder/lib/pkgconfig"
cd shared
../../ffmpeg-9.1/configure "${platform[@]}" --cc="$cc" --enable-cross-compile \
 --disable-x86asm --disable-autodetect --disable-doc --disable-debug --disable-network \
 --disable-muxers --disable-encoders --disable-filters --disable-protocols --disable-avdevice --enable-shared --disable-static --enable-ffmpeg --enable-ffprobe \
 --pkg-config=pkg-config --enable-libdav1d --enable-protocol=file,pipe \
 --enable-encoder=mjpeg,rawvideo,ffv1 --enable-muxer=image2pipe,rawvideo,matroska \
 --enable-filter=scale,crop,format,pad,setsar,fps,split,vstack,transpose,hflip,vflip,rotate,null,trim,buffer,buffersink
printf '\noverride CFLAGS += -ffile-prefix-map=%s=.\n' "$root" >> ffbuild/config.mak
make -j"$jobs" "ffmpeg$suffix" "ffprobe$suffix"
