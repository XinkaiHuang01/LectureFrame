#!/bin/bash
# Check upstream archives even on a cached build.
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p build/deps
cd build/deps
source_archive() {
  local file=$1
  if [[ ! -s $file ]]; then
    curl -fsSL --retry 4 --retry-all-errors "$2" -o "$file.tmp"
    mv "$file.tmp" "$file"
  fi
  echo "$3  $file" | shasum -a 256 -c -
  if [[ $file == *.tar.* && ! -d ${file%.tar.*} ]]; then tar xf "$file"; fi
}
source_archive ffmpeg-9.1.tar.xz https://ffmpeg.org/releases/ffmpeg-9.1.tar.xz 1a4d394ae63d190a526cd052eb4415c156b5c5e2df37efab41a7de0b8fde2433
source_archive tesseract-5.5.1.tar.gz https://codeload.github.com/tesseract-ocr/tesseract/tar.gz/refs/tags/5.5.1 a7a3f2a7420cb6a6a94d80c24163e183cf1d2f1bed2df3bbc397c81808a57237
source_archive leptonica-1.85.0.tar.gz https://codeload.github.com/DanBloomberg/leptonica/tar.gz/refs/tags/1.85.0 c01376bce0379d4ea4bc2ec5d5cbddaa49e2f06f88242619ab8c059e21adf233
source_archive opencv-4.13.0.tar.gz https://codeload.github.com/opencv/opencv/tar.gz/refs/tags/4.13.0 1d40ca017ea51c533cf9fd5cbde5b5fe7ae248291ddf2af99d4c17cf8e13017d
source_archive eng.traineddata https://raw.githubusercontent.com/tesseract-ocr/tessdata_fast/4.1.0/eng.traineddata 7d4322bd2a7749724879683fc3912cb542f19906c83bcc1a52132556427170b2
source_archive dav1d-1.5.2.tar.gz https://code.videolan.org/videolan/dav1d/-/archive/1.5.2/dav1d-1.5.2.tar.gz 2fc0810b4cdf72784b3c107827ff10b1d83ec709a1ec1fbdbc6a932daf65ead6
