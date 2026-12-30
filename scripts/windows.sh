#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="$PWD/build/tools/bin:$PATH"
export NSISDIR="$PWD/build/deps/tools/makensis/3.13/share/nsis"
bash scripts/windows-tools.sh
bash scripts/sources.sh
bash scripts/prepare.sh windows
go run scripts/icons.go
export PATH="$PWD/build/deps/tools/llvm-mingw-20261215-ucrt-macos-universal/bin:$PATH"
mkdir -p release
rm -rf build/windows
mkdir -p build/windows/Licenses
bash scripts/helpers.sh windows build/windows
x86_64-w64-mingw32-windres -i scripts/windows.rc -o app_windows_amd64.syso -O coff
trap 'rm -f app_windows_amd64.syso' EXIT
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags=mygo_nowebview -trimpath -ldflags='-s -w -H=windowsgui' -o build/windows/LectureFrame.exe .
cp docs/LectureWave-MIT.txt build/windows/Licenses/
python3 scripts/notices.py windows build/windows/LectureFrame.exe >build/windows/Licenses/THIRD_PARTY_NOTICES.txt
python3 - <<'PY' >build/remove-files.nsh
from pathlib import Path
root = Path("build/windows")
for p in sorted(root.rglob("*")):
    if p.is_file():
        name = str(p.relative_to(root)).replace("/", "\\")
        print(f'Delete "$INSTDIR\\{name}"')
PY
build/deps/tools/makensis/3.13/bin/makensis -INPUTCHARSET UTF8 scripts/windows.nsi
cp build/deps/{ffmpeg-9.1.tar.xz,dav1d-1.5.2.tar.gz} release/
