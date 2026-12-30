"""Emit the license texts of the modules actually linked and staged helpers."""
import re
import subprocess
import sys
from pathlib import Path

if len(sys.argv) < 3 or sys.argv[1] not in ("macOS", "windows"):
    raise SystemExit("Usage: notices.py macOS|windows binary [...]")

def output(*cmd):
    return subprocess.check_output(cmd, text=True).strip()

def section(name, text):
    print("\n" + "=" * 72 + "\n" + name + "\n" + "=" * 72 + "\n")
    print(text.rstrip())

print("""LectureFrame · Third-party notices
The following notices cover their respective components only.
LectureFrame uses FFmpeg 9.1 under the LGPL version 2.1 or later.
Its shared libraries can be replaced by compatible versions.
Source archives for FFmpeg and dav1d are distributed with the release.
https://github.com/XinkaiHuang01/LectureFrame/releases/tag/v2.0.1
Build commands and upstream sources are in scripts/media.sh and scripts/sources.sh.
FFmpeg is a trademark of Fabrice Bellard, originator of the FFmpeg project.
""")
section("LectureWave / UI and build script adaptations",
        Path("docs/LectureWave-MIT.txt").read_text())
required = set()
for binary in sys.argv[2:]:
    info = output("go", "version", "-m", binary)
    modules = re.findall(r"^\s*dep\s+(\S+)\s+(\S+)", info, re.M)
    if not modules or "\t=>\t" in info:
        raise SystemExit(f"Cannot verify dependencies of {binary}")
    required.update(modules)
cache = Path(output("go", "env", "GOMODCACHE"))
section("Go / LICENSE", (Path(output("go","env","GOROOT")) / "LICENSE").read_text())
for module, version in sorted(required):
    root = cache / f"{module}@{version}"
    for file in ("LICENSE", "harfbuzz/LICENSE"):
        if file == "LICENSE" or (root/file).exists():
            section(f"{module} {version} / {file}", (root/file).read_text())

deps = Path("build/deps")
for title, filename in [
    ("FFmpeg 9.1", "ffmpeg-9.1/COPYING.LGPLv2.1"),
    ("dav1d 1.5.2", "dav1d-1.5.2/COPYING"),
    ("Leptonica 1.85.0", "leptonica-1.85.0/leptonica-license.txt"),
    ("Tesseract 5.5.1 and eng.traineddata from tessdata_fast 4.1.0",
        "tesseract-5.5.1/LICENSE"),
    ("OpenCV 4.13.0", "opencv-4.13.0/COPYRIGHT"),
    ("OpenCV 4.13.0", "opencv-4.13.0/LICENSE"),
    ("zlib", "opencv-4.13.0/3rdparty/zlib/LICENSE")
]:
    section(title + " / " + Path(filename).name, (deps/filename).read_text())
if sys.argv[1] == "windows":
    section("LLVM-MinGW / LLVM runtime libraries",
            (deps/"tools/llvm-mingw-20261215-ucrt-macos-universal/LICENSE.TXT").read_text())
    section("NSIS 3.13 / Installer", (deps/"tools/makensis/3.13/COPYING").read_text())
