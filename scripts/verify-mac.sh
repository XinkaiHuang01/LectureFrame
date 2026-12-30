#!/bin/bash
# Check exactly what Finder will mount, including signed tools and their libraries.
set -euo pipefail
cd "$(dirname "$0")/.."
variant=${1:-Universal}
case "$variant" in
  Universal) expected='x86_64 arm64';;
  arm64|x86_64) expected=$variant;;
  *) exit 2;;
esac
version=$(plutil -extract CFBundleShortVersionString raw resources/macos/Info.plist)
dmg="release/LectureFrame-$version-macOS-$variant.dmg"
hdiutil verify "$dmg" >/dev/null
mnt=$(mktemp -d "$PWD/build/mount.XXXXXX")
hdiutil attach -readonly -nobrowse -mountpoint "$mnt" "$dmg" >/dev/null
trap 'hdiutil detach "$mnt"; rmdir "$mnt"' EXIT
test "$(readlink "$mnt/Applications")" = /Applications
test -s "$mnt/.DS_Store"
tiffutil -info "$mnt/.background.tiff" 2>&1 | grep 'Image Width: 1200 Image Length: 576'
app="$mnt/LectureFrame.app"
contents=$app/Contents
bin="$contents/Helpers"
res="$contents/Resources"
libs="$contents/Frameworks"
codesign --verify --strict --deep "$app"
cmp resources/macos/Info.plist "$contents/Info.plist"
for file in frame-day.png frame-night.png; do cmp "resources/$file" "$res/$file"; done
cmp resources/macos/AppIcon.icns "$res/AppIcon.icns"
cmp build/deps/eng.traineddata "$res/tessdata/eng.traineddata"
cmp docs/LectureWave-MIT.txt "$res/Licenses/LectureWave-MIT.txt"
test -s "$res/Licenses/THIRD_PARTY_NOTICES.txt"
for exe in "$contents/MacOS/LectureFrame" "$bin"/{ffmpeg,ffprobe,page-ocr,page-align,tesseract} "$libs"/*.dylib; do
  test "$(lipo -archs "$exe")" = "$expected"
  codesign --verify --strict "$exe"
  otool -arch all -l "$exe" | awk '/minos/{n++;if($2!=13)exit 1} END{if(!n)exit 1}'
  otool -arch all -L "$exe" | awk '/^\t/{print $1}' | while read -r dep; do
    case $dep in
      /usr/lib/*|/System/Library/*) ;;
      @rpath/*) test -f "$libs/${dep#@rpath/}";;
      *) echo "Unexpected dependency: $dep" >&2; exit 1;;
    esac
  done
done
python3 - "$contents" <<'PY'
import sys
from pathlib import Path
for item in Path(sys.argv[1]).rglob('*'):
    if item.is_file() and str(Path.home()).encode() in item.read_bytes():
        raise SystemExit(f"Local home path leaked in {item.name}")
PY
if [[ $variant == Universal || $variant == "$(uname -m)" ]]; then
  "$bin/ffmpeg" -hide_banner -decoders | grep 'libdav1d'
  "$bin/ffprobe" -version | grep -F 'ffprobe version 9.1'
  "$bin/tesseract" --tessdata-dir "$res/tessdata" --list-langs | grep -x eng
  LECTUREFRAME_BIN="$bin" go test -count=1 -timeout=180s ./...
  echo "$variant passed static and native processing checks on $(uname -m)."
else
  echo "$variant passed static checks. This host is $(uname -m)."
fi
