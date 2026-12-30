# LectureFrame · 课帧

把课程录像整理成带时间书签的 PDF 讲义。拖入录像，框选课件范围，自动识别翻页，再逐页核对。录像解码、画面比对和页码识别都在本机完成。

[下载最新版](https://github.com/XinkaiHuang01/LectureFrame/releases/latest) · [如何看清小字](#如何看清小字) · [快捷键](#快捷键) · [从源码构建](docs/BUILD.md)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screens/night.png">
  <img src="docs/screens/day.png" alt="取帧台，左侧可导入文件或文件夹，右侧可选择课件区域、翻页灵敏度和页码辅助">
</picture>

Frame 是录像中的一帧，也是选取画面时的取景框。沿着胶片看，一条线逐步画成直角三角形。四个取景角框住画完的那一帧，纸角卷起，一页讲义就完成了。[查看日夜插图与图标](docs/ART.md)

## 下载与安装

| 系统 | 2.0.1 安装包 |
| --- | --- |
| macOS 13 及以上，适用于两种芯片 | [通用版 DMG](https://github.com/XinkaiHuang01/LectureFrame/releases/download/v2.0.1/LectureFrame-2.0.1-macOS-Universal.dmg) |
| macOS 13 及以上，仅 Apple 芯片 | [arm64 DMG](https://github.com/XinkaiHuang01/LectureFrame/releases/download/v2.0.1/LectureFrame-2.0.1-macOS-arm64.dmg) |
| macOS 13 及以上，仅 Intel | [x86_64 DMG](https://github.com/XinkaiHuang01/LectureFrame/releases/download/v2.0.1/LectureFrame-2.0.1-macOS-x86_64.dmg) |
| Windows 10 / 11，64 位 | [x64 安装程序](https://github.com/XinkaiHuang01/LectureFrame/releases/download/v2.0.1/LectureFrame-2.0.1-Windows-x64-Setup.exe) |

Mac 打开磁盘映像，将 LectureFrame 拖入「应用程序」。Windows 运行安装程序，默认安装到当前用户目录。各安装包都包含视频解码、画面对齐和页码识别工具。

macOS 版本使用本地临时签名，未经 Apple 公证。Windows 安装程序尚未签名。首次打开时系统可能提示无法验证发布者。请确认下载来源，并与[本版 SHA-256 校验值](https://github.com/XinkaiHuang01/LectureFrame/releases/download/v2.0.1/SHA256SUMS.txt)核对。

[下载上一版 2.0.0](https://github.com/XinkaiHuang01/LectureFrame/releases/tag/v2.0.0) · [所有版本](https://github.com/XinkaiHuang01/LectureFrame/releases)

## 从录像到讲义

1. **导入录像**　在取帧台选择文件、文件夹，或直接拖入窗口。支持一次导入多段录像，在「录像列表」搜索和切换。每段录像单独保留本次的识别设置和编辑进度。
2. **确定范围**　默认自动寻找课件边缘。可以改用全画面或手动框选，避开摄像头、聊天区和播放器控件。[查看裁切示例](docs/screens/crop.png)
3. **识别翻页**　先用「标准」。内容只有细小变化时可调到「较高」。有页码时可以框选状态栏里的当前页与总页数，或单独框选页码数字。读不到页码时仍会根据画面判断。
4. **逐页核对**　课件页按首次出现排序。可拖动排序、隐藏或恢复、手动添加和替换画面。默认裁切会作用于所有未单独裁切的页面。重新识别后可以撤销，最多保留 32 步编辑记录。
5. **导出 PDF**　按当前顺序保存 1 至 3000 个可见页，每页带录像时间书签。默认保留原录像。只有本次导出明确勾选、保存成功且源文件检查通过时，才将原录像移入废纸篓或回收站。

录像列表和编辑历史只保留到本次退出。关闭前请导出要保留的讲义。PDF 中的课件页为图片，页码辅助用于判断翻页。

![核对课件页，可在左侧预览录像，在右侧拖动缩略图调整顺序](docs/screens/editor.png)

## 如何看清小字

- **看整页**　按 `F` 进入[专注预览](docs/screens/focus.png)，收起侧栏和编辑工具。按 `F11` 切换系统全屏。
- **只看一行**　把指针放在脚注或公式上，按住 `M` 查看 3 倍局部放大图。也可以点「放大镜」保持开启。
- **连续阅读**　双击目标位置放大到 2.5 倍，再次双击还原。滚轮或双指捏合可围绕指针缩放，最高 16 倍。放大后拖动查看其他区域。
- **核对像素**　点 `1:1` 按屏幕物理像素显示，调整窗口或切换专注预览时仍会保持这个比例。点「适应」或按 `⌘ 0` 回到整页。缩放和平移只改变预览，导出范围由裁切框决定。

![按住 M 查看讲义底部小字，放大框取样自解码画面](docs/screens/magnifier.png)

## 快捷键

下表使用 Mac 键位。Windows 将 `⌘` 换为 `Ctrl`，`⌥` 换为 `Alt`，`⇧` 表示 `Shift`。

| 操作 | 快捷键 |
| --- | --- |
| 选择文件 / 文件夹 | `⌘ O` / `⌘ ⇧ O` |
| 取帧台 / 录像列表 / 搜索录像 | `⌘ 1` / `⌘ 2` / `⌘ F` |
| 识别设置 / 识别翻页 / 导出 PDF | `⌘ ,` / `⌘ Enter` / `⌘ E` |
| 后退 / 前进半秒，可长按 | `←` / `→` |
| 选择上一页 / 下一页 | `↑` / `↓` |
| 上移 / 下移课件页 | `⌥ ↑` / `⌥ ↓` |
| 添加画面 / 替换选中页 / 隐藏选中页 | `A` / `R` / `Delete` |
| 撤销 / 重做 | `⌘ Z` / `⌘ ⇧ Z` |
| 放大 / 缩小 / 适合窗口 | `⌘ +` / `⌘ −` / `⌘ 0` |
| 专注预览 / 临时放大 / 全屏 | `F` / 按住 `M` / `F11` |
| 放大后在框选与平移之间切换 | `H` |
| 取消或返回 / 查看快捷键 | `Esc` / `F1` |

点击录像时间，输入秒数或 `时:分:秒.毫秒`，按回车定位。列表切换、裁切、预览和导出示例均使用程序生成的演示课件。

## 开发与致谢

前端使用 Go 和 MyGo 的原生界面组件，沿用 LectureWave 的中文排版、分段控件、日夜外观和插画风格。相关代码与构建脚本的授权见 [LectureWave MIT 声明](docs/LectureWave-MIT.txt)。

[构建与测试说明](docs/BUILD.md)记录了各平台打包步骤和依赖。安装包附带第三方许可声明，发布页同时提供所用 FFmpeg 与 dav1d 的源码归档。
