#!/bin/bash
# Stage the media runtime next to the app, or into build/dev for Go tests.
set -euo pipefail
cd "$(dirname "$0")/.."
platform=${1:?expected arm64, x86_64, Universal or windows}
dest=${2:?expected a staging directory}
deps=build/deps
if [[ "$platform" == windows ]]; then
  bin="$dest/bin"
  libs=$bin
  data=$bin/tessdata
  export PATH="$PWD/build/deps/tools/llvm-mingw-20261215-ucrt-macos-universal/bin:$PATH"
else
  bin="$dest/Helpers"
  libs="$dest/Frameworks"
  data="$dest/Resources/tessdata"
fi
mkdir -p "$bin" "$data" "$libs"
cp "$deps/eng.traineddata" "$data/"
stage_code() {
  local relative=$1 target=$2
  case $platform in
    windows)
      x86_64-w64-mingw32-strip --strip-unneeded -o "$target" "$deps/windows/$relative"
      return;;
    Universal) lipo -create "$deps/arm64/$relative" "$deps/x86_64/$relative" -output "$target";;
    arm64|x86_64) cp "$deps/$platform/$relative" "$target";;
    *) exit 2;;
  esac
  strip -x "$target"
  codesign --force --sign - --timestamp=none "$target"
}
ext=
if [[ $platform == windows ]]; then ext=.exe; fi
for name in ffmpeg ffprobe; do stage_code "shared/$name$ext" "$bin/$name$ext"; done
for name in ocr/page-ocr ocr/tesseract vision/page-align; do stage_code "$name$ext" "$bin/${name##*/}$ext"; done
for lib in avcodec avfilter avformat avutil swresample swscale; do
  if [[ $platform == windows ]]; then
    name=$(readlink "$deps/windows/shared/lib$lib/$lib.dll")
  else
    arch=$platform
    if [[ $arch == Universal ]]; then arch=arm64; fi
    name=$(readlink "$deps/$arch/shared/lib$lib/lib$lib.dylib")
  fi
  stage_code "shared/lib$lib/$name" "$libs/$name"
done
