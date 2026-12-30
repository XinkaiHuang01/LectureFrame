# LectureFrame 界面插图与应用图标

LectureFrame 的首页是一段几何课。沿着胶片看，线段变成直角，再补上斜边、直角标记和虚线弧。四个取景角框住完整的板书，选中的画面离开胶片，在原来的位置留出一格空白。右下角翻起的纸张指向最后导出的讲义。

| 日间 · 纸上的蓝墨水 | 夜间 · 蓝底上的浅色板书 |
| --- | --- |
| [![日间取帧台](screens/day.png)](../resources/frame-day.png) | [![夜间取帧台](screens/night.png)](../resources/frame-night.png) |

两张插画保持相同构图。切换外观时，取景框、讲义和导入按钮留在原位。系统会根据插画裁切后的留白调整文件夹按钮的文字，避免盖住取景角。

## 应用图标

<img src="../resources/icon.png" width="128" height="128" alt="深蓝色取景角框住一张橙色折页">

图标只保留取景角和折页，方便在任务栏大小下辨认。应用窗口与安装窗口共用[小尺寸标志](../resources/mark.go)。[图标生成程序](../scripts/icons.go)将[矢量图标](../resources/icon.svg)渲染为 macOS 和 Windows 使用的尺寸。

## 插图制作记录

用内置图像生成工具编辑两次。第一张以 [2.0.0 的日间版画](https://github.com/XinkaiHuang01/LectureFrame/blob/v2.0.0/resources/dawn.png)为输入，第二张以本版日间图为输入。标题、按钮与提示均由 MyGo 绘制。以下保留两次使用的提示词。

### 日间 · [resources/frame-day.png](../resources/frame-day.png)

```text
Use case: precise-object-edit
Image 1 is the edit target. Create a polished alternate DAY illustration for LectureFrame, a desktop app that takes a frame from lecture video to make a page of notes. Output a full-bleed landscape 3:2 print, art only. Preserve the original's exquisite tactile Japanese woodcut / vintage screenprint finish, subtle hand-cut engraving, blue-ink registration, warm light ivory washi texture, indigo and deep ultramarine, with very selective touches of vermilion.
Make the FRAME ITSELF the hero. Transform the film into a strip of real GEOMETRY LECTURE SLIDES. Remove EVERY sun, moon, horizon, sea, landscape, wave, and sky. The sweeping dark blue 35mm filmstrip crosses the lower third of the sheet, very large at bottom left, rising at the far right, winding back on itself only near the bottom edge. Parallel rows of evenly spaced cream rectangular sprocket holes on both edges, strong continuous deep-blue cell dividers, bold flowing ribbon, hand-cut thin parallel engraved hatching in the reverse of the folded film below. Inside each frame is a miniature warm-paper course slide: the same clean diagram gradually drawn over time from one simple line segment to an elegant right-angled triangle with a dashed construction arc, plus three short straight indigo rules representing lecture notes. Keep the drawings beautifully sparse, graphic and easily legible.
Above ONE clearly vacant film cell on the right, a single frame is lifting free and becoming a beautiful ivory LANDSCAPE printed lecture handout. The main page floats centered at x=73%, y=39% of the canvas, WIDTH about 29% of canvas, slightly rotated counterclockwise, with a dark cobalt offset print shadow down-right, a distinctly folded up warm orange corner at lower right. Print a compact editorial layout on that paper: a small bold horizontal heading rule, a precisely drafted simple deep-blue right triangle with one fine compass construction arc on the left and a few neat short parallel blue rules of decreasing lengths on the right. No glyphs. The extracted paper must plainly match the smaller slides in the film below it. Emphasize the selected page with exactly FOUR distinct thick, short, clean vermilion L-shaped CROPPING CORNERS hugging the outside of the four corners of the page like camera framing marks. The corners rotate with the page and are open between. This orange frame is the strongest accent in the whole picture. Clean poster hierarchy. Leave breathing room to the right of this lifted sheet so it stays fully on canvas.
Composition constraint: the upper LEFT 55 percent of the canvas, from top down to y=59%, is completely EMPTY pale creamy paper. Clean, softly flecked grain there for overlay later, no lines or marks. Nothing in that space. No additional floating objects. No realistic words, letters, numbers, handwriting, watermarks, UI, buttons, labels, meaningful text, logos, arrows, play icons, people, mountains, paper airplanes, decorative circles or discs. No outer border, gradients, digital 3D, glossy surfaces or clip art. One unified gorgeous analog woodcut print.
```

### 夜间 · [resources/frame-night.png](../resources/frame-night.png)

```text
Use case: lighting-weather
Image 1 is the sole edit target. Make a precise NIGHT two-tone blue and gold ink colorway of this same landscape 3:2 analog woodblock print. Preserve the exact composition, film curve, every sprocket and frame division, the empty cell, the evolving geometry lesson in the individual film cells, and the same tilted single sheet, its four printed corner brackets, layout and curled bottom right corner with zero movement or redesign. Only swap the inks.
The entire warm paper background becomes a very dark near-black midnight navy-blue paper with beautiful subtle fine indigo washi grain. Keep the entire upper left area very dark, solid and quiet. The thick film strip becomes saturated deep ultramarine and electric lapis-blue with luminous delicate lines of pale gold ink finely outlining its two edges. Sprocket holes are warm pale ivory. Inside the film cells put indigo chalkboard-blue ground with the identical evolving geometry diagrams and short rules now printed in warm ivory ink. Keep the missing frame empty midnight blue. The reverse of the folded film at the very bottom shows rich lapis and violet shadow with silver-blue and pale gold engraved parallel hatching.
For the large extracted course page on the right, give it a crisp, clearly visible warm ivory paper border, a strong midnight offset shadow, rich deep cobalt-blue printed inner rectangle, and golden ochre turned-up paper corner. Preserve the exact existing triangle, right angle square, tiny dots, construction arc, bold heading rule and thinner parallel rules on this sheet, illuminated in clean warm ivory lines like chalk on an indigo board. Its exact four exterior L-shaped framing brackets become strong luminous warm amber-yellow ink. This should be the brightest accent. Crisp, restrained, refined, dramatic contrast. No glow. Preserve vintage woodcut grain: warm golden ink against deep indigos and saturated blues. No orange or red, no sun or moon or stars, no lettering, no added symbols or patterns. Keep all areas free of text and new elements. No new objects. Art only, full bleed.
```
