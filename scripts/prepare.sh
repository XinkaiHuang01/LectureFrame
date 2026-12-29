#!/bin/bash
# Source archives must have passed scripts/sources.sh first.
set -euo pipefail
cd "$(dirname "$0")/.."
case "$1" in
  arm64|x86_64) suffix=;;
  windows) suffix=.exe;;
  *) exit 2;;
esac
d=build/deps/$1
out_of_date(){
  local dest=$1
  shift
  if [[ ! -s "$dest" ]]; then return 0; fi
  for src in "$@"; do
    if [[ "$src" -nt "$dest" ]]; then return 0; fi
  done
  return 1
}
if out_of_date "$d/ocr/page-ocr$suffix" scripts/native.sh native/page_ocr.c || [[ ! -x $d/ocr/tesseract$suffix ]]; then
  bash scripts/native.sh "$1" ocr
fi
if out_of_date "$d/vision/page-align$suffix" scripts/native.sh native/opencv/*; then
  bash scripts/native.sh "$1" vision
fi
if out_of_date "$d/shared/ffmpeg$suffix" scripts/media.sh scripts/sources.sh || [[ ! -x $d/shared/ffprobe$suffix ]]; then
  bash scripts/media.sh "$1"
fi
