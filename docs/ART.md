# 一帧，成为一页

LectureWave 用海浪呼应 Wave。LectureFrame 取 Frame 的两层意思，连续影像中的一格，以及框选课件的取景框。

取帧台上，胶片边缘的齿孔和每格不同高度的太阳表现时间推移。被选中的那一帧露出纸张背面，右下角卷起，指向最后导出的讲义。夜间版沿用同一个构图，将日出换成月升。留白区承载导入操作，进入预览后，画面中心留给课件。

| 日间 | 夜间 |
| --- | --- |
| [![日出与胶片](../resources/dawn.png)](../resources/dawn.png) | [![月升与胶片](../resources/nocturne.png)](../resources/nocturne.png) |

[应用图标](../resources/icon.svg)用四个取景角、日轮和横向刻线概括这张图。[图标生成程序](../scripts/icons.go)将矢量图渲染为各平台图标，并为磁盘映像生成安装背景。

## 插图制作记录

两幅背景使用内置图像生成工具制作。标题、按钮、拖放区和其他控件由 MyGo 在运行时绘制。下方保留两次制作使用的英文提示词。

### 日间 · 文生图

输出为 [resources/dawn.png](../resources/dawn.png)。

```text
Use case: illustration-story
A single landscape 3:2 full-bleed art print, original tactile Japanese woodblock print meets midcentury cinema poster for an app about extracting one still frame from a video into a page. Art only, no UI. The literal subject is a sweeping ribbon of deep indigo 35mm FILMSTRIP with precise off-white rectangular sprocket holes along BOTH edges and repeated distinct rectangular frames. The rich blue strip enters very large from the BOTTOM LEFT, curves with fluid perspective across the lower third and up the far right side. Each film cell is a miniature photogram of the SAME graphic: a red-orange sun in different phases of rising over thin horizontal engraved blue lines, sequential motion from frame to frame. At the RIGHT around x=76%, y=38%, one individual frame lifts free like a crisp warm white rectangular sheet of paper, tilted slightly, with subtle curled page corner and blue offset layer of shadow. Its print is a stunning pure vermilion orange sun over lines of deep cobalt, matching the film frames. Clear unforgettable silhouette, unmistakable visual metaphor. Make the film big and bold, with several superimposed fold-backs along the bottom, beautiful fine parallel hand-carved blue lines and small ivory details, vibrant ultramarine, Prussian blue, indigo, warm cream, vermilion inks, tactile textured paper, rich ink grain. The entire upper LEFT 56 percent of the canvas, down to y=60%, MUST BE COMPLETELY EMPTY LIGHT WARM IVORY PAPER, just beautiful quiet natural flecked grain. Deliberate asymmetry. No background scenery, mountains, cranes, boats, people, film reels, cameras, text, letters, numbers, seals, symbols, logos, UI or borders. Edge-to-edge beautiful screenprint on washi. No photorealism, 3D or vector clipart.
```

### 夜间 · 以日间图为输入进行编辑

输出为 [resources/nocturne.png](../resources/nocturne.png)。

```text
Use case: lighting-weather
Image 1 is the edit target. Create the NIGHT colorway of this exact landscape woodblock print. Change only the palette. Preserve 3:2 full bleed composition, paper page with folded corner and printed disc, flowing filmstrip with identical perforations, blank cell and changing disc phases, all positions, shapes, scale, lines and inks. Change empty ivory sky to extremely dark midnight blue with delicate printed indigo grain and a very few tiny gold pinprick stars near the right side. ALL the left 56 percent of sky must stay very dark, quiet and completely free of subjects, later used to overlay pale text. Change vermilion sun in the extracted page AND every little film cell into the same pale warm golden moon over thin horizontal silver lines on an indigo blue night background. Keep the ivory rim and folded corner of the paper bright. Give film edges and sprockets enough light contrast, warm moonlit glints, saturated blue, violet and lapis tones, delicate gold engraving on blue woodcut curves along the very bottom. Tactile vintage woodblock grain, rich distinct color, iconic bold print. No changes to layout, no new subjects, letters, digits, watermarks, frames, borders, UI, stamps or typography.
```
