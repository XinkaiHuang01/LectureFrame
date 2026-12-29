package main

import "math"

type scannedPage struct {
	Seconds float64 `json:"seconds"`
	First   float64 `json:"first"`
	Hidden  bool    `json:"hidden"`
}

type pageVariant struct {
	run     stableRun
	seconds float64
	coarse  [scanWidth / 8 * (scanHeight / 8)]uint8
}

type detectedSlide struct {
	first    int
	variants []pageVariant
	best     int
}

type pageCollection struct {
	slides   []detectedSlide
	last     int
	level    scanSetting
	duration float64
	align    frameAligner
}

func (c *pageCollection) add(run stableRun) {
	if run.sharpFrame != nil {
		run.frame, run.sharpFrame = run.sharpFrame, nil
	}
	value := pageVariant{run: run, seconds: run.time(c.duration), coarse: coarseFrame(run.frame)}
	for i := range c.slides {
		slide := &c.slides[i]
		for j := range slide.variants {
			old := &slide.variants[j]
			if distinctNumbers(old.run, run) {
				continue
			}
			if !changed(old.run.frame, run.frame, c.level) {
				if sharper(run, old.run) {
					if run.number == 0 {
						value.run.number = old.run.number
					}
					slide.variants[j] = value
				} else if old.run.number == 0 {
					old.run.number = run.number
				}
				c.last = i
				return
			}
		}
	}
	if c.align != nil && c.addAligned(value) {
		return
	}
	if c.last >= 0 {
		slide := &c.slides[c.last]
		best := slide.variants[slide.best].run
		if !distinctNumbers(best, run) && addsContent(best.frame, run.frame) &&
			!sameThroughBlur(slide.variants[slide.best], value) {
			slide.best = len(slide.variants)
			slide.variants = append(slide.variants, value)
			return
		}
	}
	for i := range c.slides {
		slide := &c.slides[i]
		// The richest phase is the one eligible to replace the displayed frame.
		for offset := range slide.variants {
			j := (slide.best + offset) % len(slide.variants)
			old := slide.variants[j]
			if distinctNumbers(old.run, run) || !sameThroughBlur(old, value) {
				continue
			}
			c.addVariant(i, j, value)
			return
		}
	}
	c.last = len(c.slides)
	c.slides = append(c.slides, detectedSlide{first: run.first, variants: []pageVariant{value}})
}

func coarseFrame(frame []byte) [scanWidth / 8 * (scanHeight / 8)]uint8 {
	var result [scanWidth / 8 * (scanHeight / 8)]uint8
	for y := 0; y < scanHeight; y += 8 {
		for x := 0; x < scanWidth; x += 8 {
			var sum int
			for dy := 0; dy < 8; dy += 2 {
				for dx := 0; dx < 8; dx += 2 {
					sum += int(frame[((y+dy)*scanWidth+x+dx)*3+1])
				}
			}
			result[y/8*(scanWidth/8)+x/8] = uint8(sum / 16)
		}
	}
	return result
}

func (c *pageCollection) addVariant(slideIndex, previousIndex int, value pageVariant) {
	slide := &c.slides[slideIndex]
	previous := slide.variants[previousIndex].run
	if value.run.number == 0 {
		value.run.number = previous.number
	}
	slide.variants = append(slide.variants, value)
	if previousIndex == slide.best && sharper(value.run, previous) {
		slide.best = len(slide.variants) - 1
	}
	c.last = slideIndex
}

func (c *pageCollection) addAligned(value pageVariant) bool {
	// Try the most recent group and one visually close earlier group.
	nearest, nearestScore := -1, math.MaxInt
	for i := range c.slides {
		if i == c.last {
			continue
		}
		slide := &c.slides[i]
		score, plausible := alignmentDistance(slide.variants[slide.best], value)
		if plausible && score < nearestScore {
			nearest, nearestScore = i, score
		}
	}
	for _, i := range [2]int{c.last, nearest} {
		if i < 0 {
			continue
		}
		slide := &c.slides[i]
		old := slide.variants[slide.best]
		if _, plausible := alignmentDistance(old, value); !plausible {
			continue
		}
		dx, dy, confidence := c.align(old.run.frame, value.run.frame)
		if confidence == 0 {
			continue
		}
		aligned := value
		aligned.run.frame = alignedFrame(old.run.frame, value.run.frame, dx, dy)
		aligned.coarse = coarseFrame(aligned.run.frame)
		// The correlation peak estimates where to compare. It cannot establish
		// that content stayed the same, so verify the aligned images as well.
		strict := scanSetting{tilePixels: min(c.level.tilePixels, 24), totalPixels: min(c.level.totalPixels, 120)}
		if !changed(old.run.frame, aligned.run.frame, strict) || sameThroughBlur(old, aligned) ||
			(confidence >= .7 && matchesAfterCompression(old.run.frame, aligned.run.frame, strict)) {
			c.addVariant(i, slide.best, value)
			return true
		}
	}
	return false
}

func alignmentDistance(a, b pageVariant) (int, bool) {
	if distinctNumbers(a.run, b.run) {
		return 0, false
	}
	var total, brightnessDelta int
	var lowA, lowB, highA, highB uint8 = 255, 255, 0, 0
	for i, first := range a.coarse {
		second := b.coarse[i]
		lowA, highA = min(lowA, first), max(highA, first)
		lowB, highB = min(lowB, second), max(highB, second)
		delta := int(first) - int(second)
		total += absInt(delta)
		brightnessDelta += delta
	}
	// A few pixels of motion can change many 8x8 cells on a dense slide.
	// Reserve exact comparisons for after the offset has been estimated.
	return total, highA-lowA >= 25 && highB-lowB >= 25 &&
		total <= 44*len(a.coarse) && absInt(brightnessDelta) <= 16*len(a.coarse)
}

func (c *pageCollection) pages() []scannedPage {
	var pages []scannedPage
	for _, slide := range c.slides {
		first := float64(slide.first) / sampleRate
		for i, variant := range slide.variants {
			pages = append(pages, scannedPage{Seconds: variant.seconds, First: first, Hidden: i != slide.best})
		}
	}
	return pages
}

func distinctNumbers(a, b stableRun) bool {
	return a.number != 0 && b.number != 0 && a.number != b.number
}

func sharper(a, b stableRun) bool {
	return a.quality > b.quality+b.quality/8 && a.quality > 0
}

func sameThroughBlur(a, b pageVariant) bool {
	if !sharper(a.run, b.run) && !sharper(b.run, a.run) {
		return false
	}
	var total, strong int
	var minA, minB, maxA, maxB uint8 = 255, 255, 0, 0
	for i, value := range a.coarse {
		minA, maxA = min(minA, value), max(maxA, value)
		minB, maxB = min(minB, b.coarse[i]), max(maxB, b.coarse[i])
		delta := absInt(int(value) - int(b.coarse[i]))
		total += delta
		if delta > 19 {
			strong++
		}
	}
	if maxA-minA < 25 || maxB-minB < 25 || total > 4*len(a.coarse) || strong > len(a.coarse)/60 {
		return false
	}
	if a.run.quality < b.run.quality {
		a, b = b, a
	}
	return blurSupportsMatch(a.run.frame, b.run.frame)
}

// When two pages have nearly the same coarse layout, verify that smoothing
// the sharper frame explains the differences before treating them as one page.
func blurSupportsMatch(sharp, soft []byte) bool {
	for _, shift := range [5][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if matchesSmoothedFrame(sharp, soft, shift[0], shift[1]) {
			return true
		}
	}
	return false
}

func matchesSmoothedFrame(sharp, soft []byte, shiftX, shiftY int) bool {
	const stride = scanWidth * 3
	var original, mild, broad int
	for y := 3; y < scanHeight-3; y += 2 {
		for x := 3; x < scanWidth-3; x += 2 {
			i := y*stride + x*3 + 1
			target := int(soft[i+shiftY*stride+shiftX*3])
			original += absInt(int(sharp[i]) - target)
			for radius := 1; radius <= 2; radius++ {
				var sum int
				for dy := -radius; dy <= radius; dy += radius {
					for dx := -radius; dx <= radius; dx += radius {
						sum += int(sharp[i+dy*stride+dx*3])
					}
				}
				if radius == 1 {
					mild += absInt(sum/9 - target)
				} else {
					broad += absInt(sum/9 - target)
				}
			}
		}
	}
	return original > 0 && min(mild, broad)*100 <= original*82
}

// Compare against nearby unchanged pixels in both images to distinguish
// ink appearing on a background from previously visible ink disappearing.
func addsContent(a, b []byte) bool {
	const stride = scanWidth * 3
	var added, removed, differences, header, retainedEdges int
	for y := 3; y < scanHeight-3; y++ {
		for x := 3; x < scanWidth-3; x++ {
			i := y*stride + x*3
			if colorDistance(a, b, i, i) <= 1500 {
				j := i + 3
				if colorDistance(a, a, i, j) > 2200 && colorDistance(a, b, j, j) <= 600 {
					retainedEdges++
				}
				continue
			}
			differences++
			if y < scanHeight/6 {
				header++
			}
			var before, after int
			for _, j := range [4]int{i - 9, i + 9, i - 3*stride, i + 3*stride} {
				if colorDistance(a, b, j, j) > 600 {
					continue
				}
				if colorDistance(a, a, i, j) <= 600 && colorDistance(b, a, i, j) > 1500 {
					before++
				}
				if colorDistance(b, b, i, j) <= 600 && colorDistance(a, b, i, j) > 1500 {
					after++
				}
			}
			if before > after {
				added++
			} else if after > before {
				removed++
			}
		}
	}
	return retainedEdges >= 40 && added >= 60 && added*2 >= differences && removed <= max(12, added/10) &&
		differences <= scanWidth*scanHeight/9 && header <= 40
}

func colorDistance(a, b []byte, i, j int) int {
	r, g, blue := int(a[i])-int(b[j]), int(a[i+1])-int(b[j+1]), int(a[i+2])-int(b[j+2])
	return r*r + g*g + blue*blue
}

func focusScore(frame []byte) int64 {
	var score int64
	const stride = scanWidth * 3
	for y := 1; y < scanHeight-1; y += 2 {
		for x := 1; x < scanWidth-1; x += 2 {
			i := y*stride + x*3 + 1
			center := int(frame[i])
			dx := absInt(center - int(frame[i+3]))
			dy := absInt(center - int(frame[i+stride]))
			if dx >= 24 && absInt(int(frame[i+stride])-int(frame[i+stride+3])) >= 18 {
				score += int64(dx * dx)
			}
			if dy >= 24 && absInt(int(frame[i+3])-int(frame[i+stride+3])) >= 18 {
				score += int64(dy * dy)
			}
		}
	}
	return score
}
