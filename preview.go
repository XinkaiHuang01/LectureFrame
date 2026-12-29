package main

import (
	"context"
	"errors"
	"image"
	"time"

	"github.com/egoist/mygo/ui"
)

type frameKey struct {
	path string
	at   float64
	box  pixelBox
}

type previewState struct {
	key     frameKey
	image   *ui.Bitmap
	failure string
	request *previewRequest
}
type previewRequest struct{ cancel context.CancelFunc }

func (p *previewState) clear() {
	if p.request != nil {
		p.request.cancel()
	}
	*p = previewState{}
}

func fullFrame(r *recording) frameKey {
	return frameKey{r.Path, r.At, pixelBox{W: r.Width, H: r.Height}}
}

func (s *studio) ready() bool {
	return s.active != nil && !s.active.Trashed && s.preview.request == nil && s.preview.image != nil && s.preview.key == fullFrame(s.active)
}

// Fetch the source pixels once per timestamp. Pan, zoom and crop then use
// regions of that same frame, without a JPEG encode or another decoder seek.
func (m mediaTools) previewBitmap(ctx context.Context, v video, key frameKey) (*ui.Bitmap, error) {
	if v.Width > 8192 || v.Height > 8192 || v.Width*v.Height > 36_000_000 {
		// Limit the working set for oversized panoramas.
		data, err := m.frame(ctx, v, key.at, key.box, 6144)
		if err != nil {
			return nil, err
		}
		return ui.DecodeBitmap(data)
	}
	pix, err := m.readFrame(ctx, v, key.at, key.box, 0, true)
	if err != nil {
		return nil, err
	}
	if len(pix) != v.Width*v.Height*4 {
		return nil, errors.New("预览画面不完整，请选择其他时间。")
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return ui.NewBitmap(&image.RGBA{Pix: pix, Stride: 4 * v.Width, Rect: image.Rect(0, 0, v.Width, v.Height)}), nil
}

func (s *studio) fetchPreview() {
	r := s.active
	if s.post == nil || r == nil || r.Trashed {
		return
	}
	key := fullFrame(r)
	p := &s.preview
	if p.key == key {
		return
	}
	if p.request != nil {
		p.request.cancel()
	}
	v := r.video
	ctx, cancel := context.WithCancel(s.ctx)
	task := &previewRequest{cancel}
	deferSeek := p.image != nil || p.request != nil
	p.key, p.failure, p.request = key, "", task
	async(s, func() (*ui.Bitmap, error) {
		defer cancel()
		if deferSeek {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(38 * time.Millisecond):
			}
		}
		return s.media.previewBitmap(ctx, v, key)
	}, func(b *ui.Bitmap, err error) {
		if p.request != task {
			return
		}
		p.request = nil
		p.image = b
		if err != nil {
			p.failure = err.Error()
		}
	})
}

// Only visible rows request thumbnails. Limit both child processes and
// retained bitmaps, even for a three-thousand-page recording.
type thumbnailCache struct {
	images  map[frameKey]*ui.Bitmap
	order   []frameKey
	pending map[frameKey]*previewRequest
}

func (t *thumbnailCache) clear() {
	for _, job := range t.pending {
		job.cancel()
	}
	*t = thumbnailCache{}
}

func (s *studio) thumbnail(i int) *ui.Bitmap {
	t := &s.thumbs
	r := s.active
	box, err := r.cropFor(i).pixels(r.video)
	if err != nil {
		return nil
	}
	k := frameKey{r.Path, r.Pages[i].Seconds, box}
	if b, ok := t.images[k]; ok {
		return b
	}
	if r.Trashed || s.post == nil || t.pending[k] != nil || len(t.pending) >= 2 {
		return nil
	}
	if t.pending == nil {
		t.pending = make(map[frameKey]*previewRequest)
	}
	ctx, cancel := context.WithCancel(s.ctx)
	req := &previewRequest{cancel}
	t.pending[k] = req
	v := r.video
	async(s, func() (*ui.Bitmap, error) {
		defer cancel()
		data, err := s.media.frame(ctx, v, k.at, k.box, 248)
		if err != nil {
			return nil, err
		}
		return ui.DecodeBitmapScaled(data, 248)
	}, func(b *ui.Bitmap, _ error) {
		if t.pending[k] != req {
			return
		}
		delete(t.pending, k)
		if t.images == nil {
			t.images = make(map[frameKey]*ui.Bitmap)
		}
		if len(t.order) >= 96 {
			delete(t.images, t.order[0])
			t.order = t.order[1:]
		}
		t.images[k] = b
		t.order = append(t.order, k)
	})
	return nil
}
