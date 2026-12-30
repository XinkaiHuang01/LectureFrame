#!/bin/bash
# bash scripts/mac.sh [Universal|arm64|x86_64|all] [--app-only]
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="$PWD/build/tools/bin:$PATH" MACOSX_DEPLOYMENT_TARGET=13.0 CGO_ENABLED=1
export CGO_CFLAGS="-mmacosx-version-min=13.0" CGO_LDFLAGS="-mmacosx-version-min=13.0"
version=$(plutil -extract CFBundleShortVersionString raw resources/macos/Info.plist)
case ${1:-all} in
  all) targets=(Universal arm64 x86_64); archs=(arm64 x86_64);;
  Universal) targets=(Universal); archs=(arm64 x86_64);;
  arm64|x86_64) targets=("$1"); archs=("$1");;
  *) exit 2;;
esac
mkdir -p build release
bash scripts/sources.sh
go run scripts/icons.go
for arch in "${archs[@]}"; do
  bash scripts/prepare.sh "$arch"
  goarch=$arch
  if [[ $arch == x86_64 ]]; then goarch=amd64; fi
  GOARCH=$goarch CC="clang -arch $arch" go build -tags=lectureframe_bundle -trimpath -ldflags='-s -w' -o "build/main-$goarch" .
done
for variant in "${targets[@]}"; do
  app=build/$variant/LectureFrame.app
  mkdir -p build/"$variant"
  stage=$(mktemp -d "$PWD/build/$variant/bundle.XXXXXX")
  base=$stage/LectureFrame.app/Contents
  mkdir -p "$base/MacOS" "$base/Resources/Licenses"
  cp resources/macos/Info.plist "$base/"
  cp resources/macos/AppIcon.icns resources/{frame-day,frame-night}.png "$base/Resources/"
  case $variant in
    Universal) binaries=(build/main-arm64 build/main-amd64);;
    arm64) binaries=(build/main-arm64);;
    x86_64) binaries=(build/main-amd64);;
  esac
  if [[ "$variant" == Universal ]]; then
    lipo -create "${binaries[@]}" -output "$base/MacOS/LectureFrame"
  else
    cp "${binaries[0]}" "$base/MacOS/LectureFrame"
  fi
  bash scripts/helpers.sh "$variant" "$base"
  cp docs/LectureWave-MIT.txt "$base/Resources/Licenses/"
  python3 scripts/notices.py macOS "${binaries[@]}" > "$base/Resources/Licenses/THIRD_PARTY_NOTICES.txt"
  codesign -fs - --timestamp=none "$stage/LectureFrame.app"
  codesign --verify --deep --strict "$stage/LectureFrame.app"
  if [[ -d $app ]]; then rm -rf "$app"; fi
  mv "$stage/LectureFrame.app" "$app"
  rmdir "$stage"
  if [[ ${2:-} == --app-only ]]; then continue; fi
  dmg="release/LectureFrame-$version-macOS-$variant.dmg"
  dmgbuild -s scripts/dmg.py -D "app=$app" LectureFrame "$dmg"
  hdiutil verify "$dmg"
done
cp build/deps/{ffmpeg-9.1.tar.xz,dav1d-1.5.2.tar.gz} release/
