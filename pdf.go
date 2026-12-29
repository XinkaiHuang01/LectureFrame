package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"image/color"
	"image/jpeg"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

func videoTime(t float64) string {
	ms := int64(math.Round(t * 1000))
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, (ms/60000)%60, (ms/1000)%60, ms%1000)
}

type pdfPage struct {
	Seconds float64
	Box     pixelBox
}

func writePDF(ctx context.Context, m mediaTools, path string, v video, pages []pdfPage) error {
	return writePDFProgress(ctx, m, path, v, pages, nil)
}

func writePDFProgress(ctx context.Context, m mediaTools, path string, v video, pages []pdfPage, progress func(int)) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".slideframe-*.pdf")
	if err != nil {
		return fmt.Errorf("无法创建 PDF：%w", err)
	}
	defer tmp.Close()
	defer os.Remove(tmp.Name())

	if err := composePDF(ctx, tmp, m, v, pages, progress); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("保存 PDF 失败：%w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("关闭 PDF 文件失败：%w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("无法保存 PDF：%w", err)
	}
	return nil
}

// Record byte offsets as objects are emitted so only one page image is held
// in memory, even when exporting a long recording.
type pdfOutput struct {
	writer  *bufio.Writer
	offsets []int64
	offset  int64
	err     error
}

func (p *pdfOutput) write(data []byte) {
	if p.err == nil {
		n, err := p.writer.Write(data)
		p.offset += int64(n)
		p.err = err
	}
}

func (p *pdfOutput) print(format string, args ...any) {
	p.write(fmt.Appendf(nil, format, args...))
}

func (p *pdfOutput) begin(object int) {
	p.offsets[object] = p.offset
	p.print("%d 0 obj\n", object)
}

func (p *pdfOutput) stream(object int, dictionary string, data []byte) {
	p.begin(object)
	p.print("<< %s /Length %d >>\nstream\n", dictionary, len(data))
	p.write(data)
	p.write([]byte("\nendstream\nendobj\n"))
}

func composePDF(ctx context.Context, out io.Writer, m mediaTools, v video, pages []pdfPage, progress func(int)) error {
	if len(pages) == 0 {
		return fmt.Errorf("没有可导出的课件页。")
	}
	const catalog, tree, outlines, firstPage, stride = 1, 2, 3, 4, 4
	lastPage := firstPage + (len(pages)-1)*stride
	p := pdfOutput{writer: bufio.NewWriter(out), offsets: make([]int64, lastPage+stride)}
	p.write([]byte("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n"))
	p.begin(catalog)
	p.print("<< /Type /Catalog /Pages %d 0 R /Outlines %d 0 R >>\nendobj\n", tree, outlines)

	var kids strings.Builder
	for index := range pages {
		fmt.Fprintf(&kids, "%d 0 R ", firstPage+stride*index)
	}
	p.begin(tree)
	p.print("<< /Type /Pages /Kids [%s] /Count %d >>\nendobj\n", kids.String(), len(pages))
	p.begin(outlines)
	p.print("<< /Type /Outlines /First %d 0 R /Last %d 0 R /Count %d >>\nendobj\n",
		firstPage+3, lastPage+3, len(pages))

	const maxSide = 960.0
	for index, page := range pages {
		if err := ctx.Err(); err != nil {
			return err
		}
		seconds, box := page.Seconds, page.Box
		scale := maxSide / float64(max(box.W, box.H))
		width, height := float64(box.W)*scale, float64(box.H)*scale
		if p.err != nil {
			return fmt.Errorf("写入 PDF 失败：%w", p.err)
		}
		frame, err := m.frame(ctx, v, seconds, box, 0)
		if err != nil {
			return fmt.Errorf("第 %d 页（%s）：%w", index+1, videoTime(seconds), err)
		}
		config, err := jpeg.DecodeConfig(bytes.NewReader(frame))
		if err != nil {
			return fmt.Errorf("第 %d 页的截图无法读取：%w", index+1, err)
		}
		pageObject := firstPage + index*stride
		imageObject, contentObject, outlineObject := pageObject+1, pageObject+2, pageObject+3
		p.begin(pageObject)
		p.print("<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %.5f %.5f] /Resources << /XObject << /Slide %d 0 R >> >> /Contents %d 0 R >>\nendobj\n",
			tree, width, height, imageObject, contentObject)

		colorSpace := "/DeviceRGB"
		if config.ColorModel == color.GrayModel {
			colorSpace = "/DeviceGray"
		}
		image := fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /BitsPerComponent 8 /ColorSpace %s /Filter /DCTDecode",
			config.Width, config.Height, colorSpace)
		p.stream(imageObject, image, frame)
		p.stream(contentObject, "", fmt.Appendf(nil, "q\n%.5f 0 0 %.5f 0 0 cm\n/Slide Do\nQ\n", width, height))

		p.begin(outlineObject)
		p.print("<< /Title <FEFF")
		for _, code := range utf16.Encode([]rune(fmt.Sprintf("第 %d 页 · %s", index+1, videoTime(seconds)))) {
			p.print("%04X", code)
		}
		p.print("> /Parent %d 0 R /Dest [%d 0 R /Fit]", outlines, pageObject)
		if index > 0 {
			p.print(" /Prev %d 0 R", outlineObject-stride)
		}
		if index+1 < len(pages) {
			p.print(" /Next %d 0 R", outlineObject+stride)
		}
		p.write([]byte(" >>\nendobj\n"))
		if p.err == nil && progress != nil {
			progress(index + 1)
		}
	}

	xref := p.offset
	p.print("xref\n0 %d\n0000000000 65535 f \n", len(p.offsets))
	for _, offset := range p.offsets[1:] {
		if offset >= 10_000_000_000 {
			return fmt.Errorf("PDF 文件太大，请分批导出。")
		}
		p.print("%010d 00000 n \n", offset)
	}
	p.print("trailer\n<< /Size %d /Root %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(p.offsets), catalog, xref)
	if p.err != nil {
		return fmt.Errorf("写入 PDF 失败：%w", p.err)
	}
	if err := p.writer.Flush(); err != nil {
		return fmt.Errorf("写入 PDF 失败：%w", err)
	}
	return nil
}
