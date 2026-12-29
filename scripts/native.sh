#!/bin/bash
# The worker receives raw 8-bit pixels. Leptonica only needs its built-in PNM reader.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
deps=$PWD/build/deps
arch=$1
base=$deps/$arch
prefix=$base/prefix
jobs=${JOBS:-6}
export PATH="$root/build/tools/bin:$PATH"
mkdir -p "$base"/{ocr,vision}
opts=(-G Ninja -DCMAKE_BUILD_TYPE=Release -DBUILD_SHARED_LIBS=OFF -DCMAKE_INSTALL_PREFIX="$prefix"
      -DCMAKE_C_FLAGS="-ffile-prefix-map=$root=." -DCMAKE_CXX_FLAGS="-ffile-prefix-map=$root=.")
suffix=
case $arch in
  arm64|x86_64)
    export MACOSX_DEPLOYMENT_TARGET=13.0
    opts+=(-DCMAKE_SYSTEM_NAME=Darwin -DCMAKE_SYSTEM_PROCESSOR="$arch" -DCMAKE_OSX_DEPLOYMENT_TARGET=13.0 -DCMAKE_OSX_ARCHITECTURES="$arch")
    cc=(clang -arch "$arch")
    cxx=(clang++ -arch "$arch" -Wl,-dead_strip)
    strip=(strip -x);;
  windows)
    export PATH="$deps/tools/llvm-mingw-20261215-ucrt-macos-universal/bin:$PATH"
    triplet=x86_64-w64-mingw32
    opts+=(-DCMAKE_SYSTEM_NAME=Windows -DCMAKE_SYSTEM_PROCESSOR=AMD64 -DCMAKE_C_COMPILER=$triplet-clang
           -DCMAKE_CXX_COMPILER=$triplet-clang++ -DCMAKE_RC_COMPILER=$triplet-windres
           -DCMAKE_EXE_LINKER_FLAGS=-static -DSW_BUILD=OFF)
    cc=($triplet-clang)
    cxx=($triplet-clang++ -static)
    suffix=.exe
    strip=($triplet-strip --strip-unneeded);;
  *) exit 2;;
esac
build_ocr() {
  cmake -S "$deps/leptonica-1.85.0" -B "$base/lept" "${opts[@]}" \
    -DBUILD_PROG=OFF -DENABLE_ZLIB=OFF -DENABLE_PNG=OFF -DENABLE_GIF=OFF -DENABLE_JPEG=OFF \
    -DENABLE_TIFF=OFF -DENABLE_WEBP=OFF -DENABLE_OPENJPEG=OFF
  cmake --build "$base/lept" --parallel "$jobs" --target install
  # The optional debug caption font is stored as a TIFF. The number reader
  # consumes raw pixels or PNM, so it never uses the debug image renderer.
  local ocr_flags="-ffile-prefix-map=$root=. -DTESSERACT_DISABLE_DEBUG_FONTS"
  # Tesseract 5.5.1 uses getenv without its declaring header on LLVM-MinGW.
  if [[ $arch == windows ]]; then
    ocr_flags+=" -include cstdlib"
  fi
  cmake -S "$deps/tesseract-5.5.1" -B "$base/tess" "${opts[@]}" \
    -DCMAKE_CXX_FLAGS="$ocr_flags" \
    -DCMAKE_PREFIX_PATH="$prefix" -DBUILD_TRAINING_TOOLS=OFF -DBUILD_TESTS=OFF -DGRAPHICS_DISABLED=ON \
    -DLEPT_TIFF_RESULT=1 -DDISABLE_TIFF=ON -DDISABLE_ARCHIVE=ON -DDISABLE_CURL=ON -DENABLE_NATIVE=OFF -DOPENMP_BUILD=OFF
  cmake --build "$base/tess" --parallel "$jobs" --target install
  "${cc[@]}" -std=c11 -O2 -I"$prefix/include" -c native/page_ocr.c -o "$base/page_ocr.o"
  "${cxx[@]}" -o "$base/ocr/page-ocr$suffix" "$base/page_ocr.o" "$prefix"/lib/*tesseract*.a "$prefix"/lib/*leptonica*.a
  cp "$prefix/bin/tesseract$suffix" "$base/ocr/"
  "${strip[@]}" "$base/ocr/page-ocr$suffix" "$base/ocr/tesseract$suffix"
}
build_vision() {
  cmake -S "$deps/opencv-4.13.0" -B "$base/cv" "${opts[@]}" \
    -DBUILD_LIST=core,imgproc -DBUILD_TESTS=OFF -DBUILD_PERF_TESTS=OFF -DBUILD_EXAMPLES=OFF \
    -DBUILD_opencv_apps=OFF -DBUILD_JAVA=OFF -DBUILD_opencv_python2=OFF -DBUILD_opencv_python3=OFF \
    -DWITH_OPENCL=OFF -DWITH_IPP=OFF -DWITH_ITT=OFF -DWITH_LAPACK=OFF -DWITH_EIGEN=OFF \
    -DWITH_TBB=OFF -DWITH_OPENMP=OFF -DWITH_ADE=OFF -DWITH_PROTOBUF=OFF -DWITH_CAROTENE=OFF \
    -DWITH_FFMPEG=OFF -DWITH_AVFOUNDATION=OFF -DWITH_QUIRC=OFF -DWITH_OPENCLAMDBLAS=OFF \
    -DWITH_JPEG=OFF -DWITH_PNG=OFF -DWITH_TIFF=OFF -DWITH_WEBP=OFF -DWITH_OPENJPEG=OFF \
    -DCPU_DISPATCH= -DOPENCV_DOWNLOAD_TRIES_LIST= -DENABLE_PRECOMPILED_HEADERS=OFF
  # OpenCV records compiler flags and tool paths in its runtime build information.
  python3 - "$base/cv" "$root" <<'PY'
import sys
from pathlib import Path
for filename in ("modules/core/version_string.inc", "opencv_data_config.hpp"):
    src = Path(sys.argv[1]) / filename
    text = src.read_text().replace(sys.argv[2], ".").replace(str(Path.home()), "~")
    if src.read_text() != text:
        src.write_text(text)
PY
  cmake --build "$base/cv" --parallel "$jobs" --target opencv_imgproc
  cmake -S native/opencv -B "$base/align" "${opts[@]}" -DOpenCV_DIR="$base/cv"
  cmake --build "$base/align" --parallel "$jobs"
  cp "$base/align/page-align$suffix" "$base/vision/"
  "${strip[@]}" "$base/vision/page-align$suffix"
}
case ${2:-both} in
  ocr) build_ocr;;
  vision) build_vision;;
  both) build_ocr; build_vision;;
  *) exit 2;;
esac
