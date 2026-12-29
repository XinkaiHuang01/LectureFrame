#!/bin/bash
# Cross-compile on an Apple Silicon Mac. Archives may be supplied offline.
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p build/deps/tools build/downloads
fetch() {
  local target=$1 file=build/downloads/$2 digest=$3 url=$4
  if [[ -d build/deps/tools/$target ]]; then return; fi
  if [[ ! -s $file ]]; then
    if [[ $url == https://ghcr.io/* ]]; then
      local token
      token=$(curl -fsSL --retry 3 'https://ghcr.io/token?service=ghcr.io&scope=repository:homebrew/core/makensis:pull' | python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])')
      curl -fLsS --retry 4 --retry-all-errors -H "Authorization: Bearer $token" "$url" -o "$file.tmp"
    else
      curl -fLsS --retry 4 --retry-all-errors "$url" -o "$file.tmp"
    fi
    mv "$file.tmp" "$file"
  fi
  echo "$digest  $file" | shasum -a 256 -c -
  tar xf "$file" -C build/deps/tools
  test -d "build/deps/tools/$target"
}
fetch llvm-mingw-20261215-ucrt-macos-universal llvm-mingw.tar.xz b4351e7d29b9b0a706802a29e9006b0c617e06608d8d781d521d463c783bf46c https://github.com/mstorsjo/llvm-mingw/releases/download/20261215/llvm-mingw-20261215-ucrt-macos-universal.tar.xz
fetch makensis/3.13 makensis.tar.gz 02605964f5fb05003331867c10cf89dbfa0bf4eeeca7ee397787a4d8084837ac https://ghcr.io/v2/homebrew/core/makensis/blobs/sha256:02605964f5fb05003331867c10cf89dbfa0bf4eeeca7ee397787a4d8084837ac
