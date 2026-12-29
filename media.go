package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const probeTimeout = 20 * time.Second
const sampleRate = 4
const scanWidth = 256
const scanHeight = 144

type mediaTools struct{ FFmpeg, FFprobe string }
type video struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Path     string  `json:"-"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Duration float64 `json:"duration"`
}
type cropBox struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}
type pixelBox struct{ X, Y, W, H int }

func (v video) validTime(t float64) bool {
	return !math.IsNaN(t) && t >= 0 && t < v.Duration
}

func (m mediaTools) probe(ctx context.Context, path string) (video, error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return video{}, errors.New("无法读取这个视频文件。")
	}
	raw, err := mediaCommand(ctx, m.FFprobe, "-v", "error", "-select_streams", "V:0",
		"-show_entries", "stream=width,height,duration:stream_side_data=rotation:format=duration",
		"-of", "json", "-protocol_whitelist", "file", "-i", path).Output()
	if err != nil {
		return video{}, mediaError(ctx, err, "读取视频信息失败")
	}
	var data struct {
		Streams []struct {
			Width, Height int
			Duration      string
			SideData      []struct{ Rotation float64 } `json:"side_data_list"`
		}
		Format struct{ Duration string }
	}
	if err := json.Unmarshal(raw, &data); err != nil || len(data.Streams) == 0 {
		return video{}, errors.New("没有找到可处理的视频画面。")
	}
	s := data.Streams[0]
	for _, side := range s.SideData {
		if math.Abs(math.Mod(side.Rotation, 180)) == 90 {
			s.Width, s.Height = s.Height, s.Width
			break
		}
	}
	duration, _ := strconv.ParseFloat(s.Duration, 64)
	if duration <= 0 || math.IsNaN(duration) {
		duration, _ = strconv.ParseFloat(data.Format.Duration, 64)
	}
	if !(duration > 0) || math.IsInf(duration, 0) || s.Width < 12 || s.Height < 12 {
		return video{}, errors.New("无法确定录像时长或画面尺寸。")
	}
	return video{Name: info.Name(), Path: path, Width: s.Width, Height: s.Height, Duration: duration}, nil
}

func (c cropBox) pixels(v video) (pixelBox, error) {
	for _, value := range []float64{c.X, c.Y, c.W, c.H} {
		if math.IsNaN(value) || value < 0 || value > 1.000001 {
			return pixelBox{}, errors.New("裁切区域无效。")
		}
	}
	if c.X+c.W > 1.000001 || c.Y+c.H > 1.000001 {
		return pixelBox{}, errors.New("裁切区域超出视频画面。")
	}
	x := int(math.Round(c.X * float64(v.Width)))
	y := int(math.Round(c.Y * float64(v.Height)))
	right := int(math.Round((c.X + c.W) * float64(v.Width)))
	bottom := int(math.Round((c.Y + c.H) * float64(v.Height)))
	p := pixelBox{x, y, right - x, bottom - y}
	if p.W < 12 || p.H < 12 {
		return pixelBox{}, errors.New("框选的区域太小。")
	}
	return p, nil
}

// Keep crop coordinates valid across changes to the decoded frame size.
func (v video) normalizedFrame() string {
	filter := fmt.Sprintf("scale=%d:%d:flags=bilinear:force_original_aspect_ratio=decrease:reset_sar=1", v.Width, v.Height)
	if v.Width%2 != 0 || v.Height%2 != 0 {
		// Chroma-subsampled formats round the padding canvas to even dimensions.
		filter += ",format=yuv444p"
	}
	return filter + fmt.Sprintf(",pad=%d:%d:(ow-iw)/2:(oh-ih)/2,setsar=1", v.Width, v.Height)
}

func (p pixelBox) filter() string {
	return fmt.Sprintf("crop=%d:%d:%d:%d:exact=1", p.W, p.H, p.X, p.Y)
}

func mediaError(ctx context.Context, err error, label string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if details := strings.TrimSpace(string(exit.Stderr)); details != "" {
			first, _, _ := strings.Cut(details, "\n")
			return fmt.Errorf("%s：%s", label, first)
		}
	}
	return fmt.Errorf("%s：%w", label, err)
}

func (m mediaTools) frame(ctx context.Context, v video, t float64, p pixelBox, width int) ([]byte, error) {
	return m.readFrame(ctx, v, t, p, width, false)
}

func (m mediaTools) readFrame(ctx context.Context, v video, t float64, p pixelBox, width int, raw bool) ([]byte, error) {
	if !v.validTime(t) {
		return nil, errors.New("时间超出视频范围。")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	filter := v.normalizedFrame() + "," + p.filter()
	if width > 0 && max(p.W, p.H) > width {
		if p.W >= p.H {
			filter += fmt.Sprintf(",scale=%d:-1:flags=lanczos", width)
		} else {
			filter += fmt.Sprintf(",scale=-1:%d:flags=lanczos", width)
		}
	}
	encoding := []string{"-c:v", "mjpeg", "-q:v", "2", "-f", "image2pipe", "pipe:1"}
	if raw {
		encoding = []string{"-c:v", "rawvideo", "-pix_fmt", "rgba", "-threads:v", "1", "-f", "rawvideo", "pipe:1"}
	}
	var pixels bytes.Buffer
	if raw {
		pixels.Grow(p.W*p.H*4 + bytes.MinRead)
	}
	get := func(at float64, accurate bool) ([]byte, error) {
		args := []string{"-hide_banner", "-loglevel", "error", "-nostdin"}
		// Even -ss 0 can skip the first packet of a transport stream.
		// Seek directly for speed. On missing timestamps, start decoding
		// earlier and discard frames up to the selected time.
		start := at
		if accurate {
			start = max(0, at-15)
		}
		if start > 0 {
			args = append(args, "-ss", fmt.Sprintf("%.6f", start))
		}
		args = append(args, "-protocol_whitelist", "file", "-i", v.Path, "-map", "0:V:0")
		if at > start {
			args = append(args, "-ss", fmt.Sprintf("%.6f", at-start))
		}
		args = append(args, "-frames:v", "1", "-vf", filter)
		cmd := mediaCommand(ctx, m.FFmpeg, append(args, encoding...)...)
		if !raw {
			return cmd.Output()
		}
		pixels.Reset()
		cmd.Stdout = &pixels
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		err := cmd.Run()
		if exit, ok := err.(*exec.ExitError); ok {
			exit.Stderr = stderr.Bytes()
		}
		return pixels.Bytes(), err
	}
	frame, err := get(t, false)
	if (err != nil || len(frame) == 0) && ctx.Err() == nil && t > 0 {
		frame, err = get(t, true)
		if (err != nil || len(frame) == 0) && ctx.Err() == nil && v.Duration-t < 1 {
			frame, err = get(max(0, t-.35), true)
		}
	}
	if err != nil {
		return nil, mediaError(ctx, err, "截取画面失败")
	}
	if len(frame) == 0 {
		return nil, errors.New("这个时间没有可用的画面。")
	}
	return frame, nil
}

type scanSetting struct {
	tilePixels  int
	totalPixels int
	stableAfter int
}

var scanSettings = map[string]scanSetting{
	"sensitive": {tilePixels: 5, totalPixels: 94, stableAfter: 2},
	// A cursor can leave two small marks in a difference image, one at each position.
	"normal":  {tilePixels: 64, totalPixels: 220, stableAfter: 4},
	"relaxed": {tilePixels: 88, totalPixels: 564, stableAfter: 5},
}

// Check both local changes and differences spread across the slide.
func changed(a, b []byte, setting scanSetting) bool {
	const tileW, tileH = 16, 12
	var total int
	for y := 0; y < scanHeight; y += tileH {
		for x := 0; x < scanWidth; x += tileW {
			var count int
			for dy := 0; dy < tileH; dy++ {
				offset := ((y+dy)*scanWidth + x) * 3
				for dx := 0; dx < tileW; dx++ {
					i := offset + dx*3
					dr, dg, db := int(a[i])-int(b[i]), int(a[i+1])-int(b[i+1]), int(a[i+2])-int(b[i+2])
					if dr*dr+dg*dg+db*db > 1500 {
						count++
					}
				}
			}
			total += count
			if count >= setting.tilePixels {
				return true
			}
		}
	}
	return total > setting.totalPixels
}

type stableRun struct {
	frame, sharpFrame       []byte
	first, last             int
	number                  int
	quality, initialQuality int64
	sharpAt                 int
}

func (r *stableRun) measure(frame []byte, index int) {
	score := focusScore(frame)
	if score > r.quality {
		r.quality = score
		r.sharpAt = index
		if score > r.initialQuality+r.initialQuality/8 {
			r.sharpFrame = append(r.sharpFrame[:0], frame...)
		}
	}
}

func (r stableRun) time(duration float64) float64 {
	// Use the middle of the stable interval, clear of either transition.
	index := r.first + (r.last-r.first)/2
	if r.quality > r.initialQuality+r.initialQuality/8 {
		index = r.sharpAt
	}
	return min(max(0, duration-0.001), float64(index)/sampleRate)
}

func (m mediaTools) scan(ctx context.Context, v video, p pixelBox, level scanSetting, progress func(float64)) ([]scannedPage, error) {
	return m.detectPages(ctx, v, p, level, progress, pixelBox{}, nil, nil)
}

func (m mediaTools) detectPages(ctx context.Context, v video, p pixelBox, level scanSetting, progress func(float64), area pixelBox, reader *pageReader, ocrError func(error)) ([]scannedPage, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	visual := fmt.Sprintf("%s,scale=%d:%d:flags=area,format=rgb24", p.filter(), scanWidth, scanHeight)
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin", "-protocol_whitelist", "file", "-i", v.Path,
		"-an", "-sn", "-dn"}
	width, height := scanWidth, scanHeight
	if reader == nil {
		args = append(args, "-map", "0:V:0", "-vf", fmt.Sprintf("%s,fps=%d,%s", v.normalizedFrame(), sampleRate, visual))
	} else {
		width = max(width, reader.width)
		height += reader.height
		hint := fmt.Sprintf("%s,scale=%d:%d:flags=lanczos,format=rgb24", area.filter(), reader.width, reader.height)
		filter := fmt.Sprintf("[0:V:0]%s,fps=%d,split[video][numbers];[video]%s,pad=%d:ih[v];[numbers]%s,pad=%d:ih[n];[v][n]vstack[out]",
			v.normalizedFrame(), sampleRate, visual, width, hint, width)
		args = append(args, "-filter_complex", filter, "-map", "[out]")
	}
	args = append(args, "-c:v", "rawvideo", "-threads:v", "1", "-f", "rawvideo", "pipe:1")
	cmd := mediaCommand(ctx, m.FFmpeg, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, mediaError(ctx, err, "启动识别失败")
	}
	var active, candidate stableRun
	buf := make([]byte, scanWidth*scanHeight*3)
	frame := buf
	combined := reader != nil
	if combined {
		defer reader.close()
		frame = make([]byte, width*height*3)
	}
	var numberBuf []byte
	if reader != nil {
		numberBuf = make([]byte, reader.width*reader.height*3)
	}
	copyRows := func(dst, src []byte, rowBytes, rows int) {
		for y := 0; y < rows; y++ {
			copy(dst[y*rowBytes:(y+1)*rowBytes], src[y*width*3:y*width*3+rowBytes])
		}
	}
	index := 0
	number, previousReading := 0, 0
	// A confirmed page number can corroborate a smaller visual change.
	// Without readable numbers the selected visual thresholds still apply.
	assisted := level
	assisted.tilePixels = min(level.tilePixels, scanSettings["normal"].tilePixels, 24)
	assisted.totalPixels = min(level.totalPixels, scanSettings["normal"].totalPixels, 135)
	pages := pageCollection{last: -1, duration: v.Duration, level: level, align: m.frameAligner(ctx)}
	for {
		_, err = io.ReadFull(pipe, frame)
		if err != nil {
			break
		}
		if combined {
			copyRows(buf, frame, scanWidth*3, scanHeight)
		}
		if reader != nil && index%2 == 0 {
			copyRows(numberBuf, frame[scanHeight*width*3:], reader.width*3, reader.height)
			reading, readErr := reader.read(ctx, numberBuf)
			number = 0
			if readErr != nil {
				reader = nil
				ocrError(readErr)
			} else if reading == previousReading {
				number = reading
			}
			previousReading = reading
		}
		if index%sampleRate == 0 {
			progress(min(0.99, float64(index)/sampleRate/v.Duration))
		}
		threshold := level
		if active.number != 0 && number != 0 && active.number != number {
			threshold = assisted
		}
		switch {
		case active.frame != nil && !changed(active.frame, buf, threshold):
			active.last = index
			active.measure(buf, index)
			// Don't attach a conflicting number to an unchanged slide.
			if active.number == 0 {
				active.number = number
			}
			candidate = stableRun{}
		case candidate.frame != nil && !changed(candidate.frame, buf, threshold):
			candidate.last = index
			candidate.measure(buf, index)
			if number != 0 && (active.number == 0 || number != active.number) {
				candidate.number = number
			}
			needed := level.stableAfter
			if active.frame == nil {
				needed = 1
			}
			if candidate.last-candidate.first >= needed {
				if active.frame != nil {
					pages.add(active)
				}
				active, candidate = candidate, stableRun{}
			}
		default:
			score := focusScore(buf)
			candidate = stableRun{frame: bytes.Clone(buf), first: index, last: index, sharpAt: index, quality: score, initialQuality: score}
		}
		index++
	}
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if waitErr != nil {
		return nil, fmt.Errorf("无法完成识别：%s", strings.TrimSpace(stderr.String()))
	}
	if err != io.EOF {
		return nil, fmt.Errorf("读取采样画面失败：%w", err)
	}
	if active.frame != nil {
		pages.add(active)
	} else if candidate.frame != nil {
		pages.add(candidate)
	} else {
		// A clip shorter than a sample interval can still contain a usable frame.
		if _, err := m.frame(ctx, v, 0, p, 320); err != nil {
			return nil, err
		}
		return []scannedPage{{}}, nil
	}
	return pages.pages(), nil
}
