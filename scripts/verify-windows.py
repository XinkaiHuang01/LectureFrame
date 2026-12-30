"""Compare the NSIS installer with the staged tree and inspect every executable."""
from pathlib import Path
from tempfile import TemporaryDirectory
import os
import re
import subprocess

root = Path(__file__).resolve().parent.parent
stage = root / "build/windows"
inspector = root / "build/deps/tools/llvm-mingw-20261215-ucrt-macos-universal/bin/llvm-objdump"
installer = root / "release/LectureFrame-2.0.1-Windows-x64-Setup.exe"
seven = os.environ.get("SEVENZIP", "7zz")
system = {"kernel32.dll", "bcrypt.dll", "ole32.dll", "shell32.dll",
          "advapi32.dll", "user32.dll", "ntdll.dll", "ws2_32.dll"}
files = {p.relative_to(stage) for p in stage.rglob("*") if p.is_file()}
required = {"LectureFrame.exe", "bin/tessdata/eng.traineddata", "Licenses/THIRD_PARTY_NOTICES.txt"}
required.update("bin/" + s + ".exe" for s in ["ffmpeg", "ffprobe", "tesseract", "page-align", "page-ocr"])
if not all(Path(p) in files for p in required):
    raise SystemExit("Missing files in staging directory")
if (stage/"Licenses/LectureWave-MIT.txt").read_bytes() != (root/"docs/LectureWave-MIT.txt").read_bytes():
    raise SystemExit("Shared code license mismatch")
with TemporaryDirectory() as folder:
    subprocess.run([seven, "x", "-y", "-o"+folder, str(installer)], check=True, stdout=subprocess.DEVNULL)
    out = Path(folder)
    if not (out / "Uninstall.exe").is_file():
        raise SystemExit("Missing uninstaller")
    removes = (root / "build/remove-files.nsh").read_text()
    for f in sorted(files):
        binary = out / f
        data = binary.read_bytes()
        if (stage/f).read_bytes() != data:
            raise SystemExit(f"Extraction mismatch for {f}")
        if str(Path.home()).encode() in data or str(Path.home()).encode("utf-16-le") in data:
            raise SystemExit(f"Local path in {f}")
        if str(f).replace("/", "\\") not in removes:
            raise SystemExit(f"Uninstaller is missing {f}")
        if f.suffix not in (".exe", ".dll"):
            continue
        meta = subprocess.check_output([str(inspector), "-p", str(binary)], text=True)
        if "coff-x86-64" not in meta:
            raise SystemExit(f"Unexpected architecture in {f}")
        if f.name == "LectureFrame.exe" and "Windows GUI" not in meta:
            raise SystemExit("Expected a graphical desktop executable")
        for dll in re.findall(r"DLL Name:\s*(\S+)", meta):
            dll = dll.lower()
            if dll not in system and not dll.startswith("api-ms-win-") and not (binary.parent/dll).is_file():
                raise SystemExit(f"Missing dependency of {f}: {dll}")
    if (out/"bin/tessdata/eng.traineddata").read_bytes() != (root/"build/deps/eng.traineddata").read_bytes():
        raise SystemExit("OCR data mismatch")
    print(f"Verified {len(files)} installed files, x64 machine types, DLL dependencies and uninstaller.")
