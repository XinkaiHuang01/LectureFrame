# 构建与测试

本仓库包含原生界面、视频处理逻辑、辅助进程源码、日夜插图和打包脚本。打包主机为 Apple 芯片 Mac，目标为 macOS 13 及以上的 arm64、x86_64、Universal，以及 Windows 10 / 11 x64。

## 准备环境

安装 Xcode 命令行工具、Go 1.27.4 和 Python 3。以下命令从仓库根目录运行，已在 Python 3.9.6 上使用。请将仓库放在不含空格的路径中，便于编译 FFmpeg。首次构建需要网络和数 GB 的可用磁盘空间。

```sh
mkdir -p build
python3 -m venv build/tools
export PATH="$PWD/build/tools/bin:$PATH"
python3 -m pip install cmake==3.31.10 ninja==1.13.2 meson==1.11.2 \
  pkgconf==2.4.3.post2 dmgbuild==1.6.5 pillow==11.3.0
go mod download
go mod verify
```

[源码清单](../scripts/sources.sh)固定 FFmpeg 9.1、dav1d 1.5.2、Tesseract 5.5.1、Leptonica 1.85.0、OpenCV 4.13.0 及页码识别数据的下载地址和 SHA-256。Windows [交叉编译工具](../scripts/windows-tools.sh)同样固定下载地址和散列。已下载的归档可离线复用。辅助工具默认使用 6 个并行任务，可设置环境变量 `JOBS`。

## 开发调试

```sh
bash scripts/sources.sh
bash scripts/prepare.sh "$(uname -m)"
bash scripts/helpers.sh "$(uname -m)" build/dev
go run .
```

开发模式从 `build/dev/Helpers` 加载 FFmpeg、ffprobe、页码识别与画面对齐工具。macOS 包从 `Contents/Helpers` 加载，Windows 从可执行文件旁的 `bin` 加载。独立调试时也可以设置 `LECTUREFRAME_BIN`。建议使用绝对路径。

无依赖的源码检出可以直接运行 `go test ./...`。缺少相应原生工具时会跳过依赖它们的测试。在构建验证中设置 `LECTUREFRAME_BIN` 后，缺失工具会使对应测试失败。

## 构建发布包

```sh
bash scripts/mac.sh all
bash scripts/windows.sh
```

- macOS 可将 `all` 替换为 `Universal`、`arm64` 或 `x86_64`。只需要应用本体时运行 `bash scripts/mac.sh Universal --app-only`。本地启动路径为 `build/Universal/LectureFrame.app`。
- Windows 在 Mac 上通过 LLVM-MinGW 和 NSIS 交叉编译，生成安装程序、卸载程序与每用户快捷方式。打包脚本自动准备工具。
- 安装包和视频解码库的上游源码归档生成在 `release/`。macOS 使用临时签名，Windows 安装程序未签名。
- 打包脚本将[共用界面与构建代码的 MIT 许可](LectureWave-MIT.txt)和第三方依赖声明 `THIRD_PARTY_NOTICES.txt` 分开存放。macOS 的许可目录为应用内的 `Contents/Resources/Licenses/`，Windows 为安装目录下的 `Licenses/`。

## 验证

```sh
go vet ./...
LECTUREFRAME_BIN="$PWD/build/dev/Helpers" go test -race -count=1 -timeout 180s ./...
LECTUREFRAME_SNAPSHOTS="$PWD/build/qa/screens" go test -count=1 -run '^TestStudioScreens$' .
```

- 测试使用合成录像，覆盖自动裁切、轻微画面抖动、动画和重复页、页码识别与失败回退、时间输入、单页裁切、排序、撤销、隐藏恢复、缩略图、预览缩放、取消导出、PDF 书签与源文件保护。
- 窗口测试覆盖 320 至 2560 宽度下的三种标题栏占位，截图由 MyGo 的界面测试器生成，包含浅色、深色、专注、放大镜和窄窗口状态。
- 可选的编解码测试额外需要能编码 H.264、HEVC、VP9、AV1 的开发版 FFmpeg。应用内置的 FFmpeg 用于解码录像和导出课件。将 `TEST_FFMPEG` 指向完整开发版后运行下列命令。

```sh
bash scripts/samples.sh
export LECTUREFRAME_SAMPLES="$PWD/build/qa/formats"
```

安装包校验需要 macOS 自带的磁盘映像工具和 7-Zip 命令行程序。若 7-Zip 不在 PATH 中，将 `SEVENZIP` 设置为 `7zz` 的完整路径。

```sh
for variant in Universal arm64 x86_64; do
  bash scripts/verify-mac.sh "$variant"
done
python3 scripts/verify-windows.py
(
  cd release
  shasum -a 256 LectureFrame-*.dmg LectureFrame-*.exe ffmpeg-9.1.tar.xz dav1d-1.5.2.tar.gz > SHA256SUMS.txt
  shasum -a 256 -c SHA256SUMS.txt
)
```

Mac 校验会只读挂载磁盘映像，检查签名、处理器架构、最低系统版本、动态库、资源和本机路径，并在通用版及当前处理器架构上调用包内工具跑测试。Windows 校验解包安装程序，逐文件比对构建目录，检查 x64 类型、DLL 依赖和卸载清单。仍需在目标系统上实际启动应用才能验证系统窗口、安装提示和原生文件对话框。

## 预览与导出

每个时间点只需解码一次完整画面，平移、缩放、局部放大和裁切复用该帧。常规录像使用 RGBA 像素，超过 8192 像素单边或 3600 万像素的超大画面会使用最长边 6144 像素的预览，以限制内存。PDF 依据源录像与裁切坐标重新取帧，独立于预览缩放。输出先写入目标目录内的临时文件，在成功结束后替换目标。

可替换的 FFmpeg 动态库在 macOS 的 `Contents/Frameworks` 或 Windows 的 `bin` 中。对应构建选项见 [scripts/media.sh](../scripts/media.sh)。如自行替换 Mac 应用内的文件，需重新签名修改后的应用。
