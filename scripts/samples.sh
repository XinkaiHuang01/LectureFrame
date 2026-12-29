#!/bin/bash
set -eu
cd "$(dirname "$0")/.."
dir=build/qa/formats
LECTUREFRAME_SNAPSHOTS=build/qa/screens go test -count=1 -run '^TestStudioScreens$' .
mkdir -p "$dir"
ff=${TEST_FFMPEG:-ffmpeg}
clip(){
 local out=$1
 shift
 "$ff" -v error -y -loop 1 -framerate 4 -i build/qa/screens/source.png -t 2 -vf "scale=640:360" -pix_fmt yuv420p "$@" "$dir/$out"
}
clip "VP9.webm" -c:v libvpx-vp9 -deadline realtime -cpu-used 8
clip "HEVC.mov" -c:v libx265 -preset ultrafast -x265-params log-level=error -tag:v hvc1
clip "AV1.mkv" -c:v libsvtav1 -preset 10
clip "课件.mp4" -c:v libx264 -preset veryfast
clip "课堂.ts" -c:v libx264
clip "录屏.avi" -c:v mpeg4
clip "回放.flv" -c:v flv
clip "录制.wmv" -c:v wmv2
"$ff" -v error -y -display_rotation 90 -i "$dir/课件.mp4" -c copy "$dir/纵向.mp4"
"$ff" -v error -y -loop 1 -framerate 4 -i build/qa/screens/source.png -t 1 -vf scale=3840:2160 -c:v libx264 -preset superfast -pix_fmt yuv420p "$dir/细则 4K.mp4"
LECTUREFRAME_SAMPLES="$dir" go test -v -count=1 -run "^TestRecordingFormats$" .
