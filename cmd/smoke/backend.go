//go:build !js

package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/platform"
)

// texture is a backend texture: the pixels of the last upload.
type texture struct {
	w, h int
	pix  []byte
}

// backend is a platform.Backend with no window. Uploads and blits are
// composed into an RGBA frame the size of the game window, which is what the
// GLFW backend puts on the screen; input comes from the script, one batch of
// events per PollEvents call.
//
// The client calls every method from its loop goroutine. The script runs on
// a goroutine of its own but only between a receive on resume and the next
// send on yield, while the loop goroutine is blocked in PollEvents — so the
// script reads client state at the point where a windowed backend would
// deliver the user's input, and never concurrently with the loop.
type backend struct {
	w, h   int
	frame  *image.RGBA
	frames int // EndFrame calls
	polls  int // PollEvents calls

	resume   chan struct{}
	yield    chan []platform.Event
	finished bool

	lastPoll atomic.Int64 // UnixNano of the last PollEvents call, for the watchdog
}

func newBackend(w, h int) *backend {
	b := &backend{
		w:      w,
		h:      h,
		frame:  image.NewRGBA(image.Rect(0, 0, w, h)),
		resume: make(chan struct{}),
		yield:  make(chan []platform.Event),
	}
	b.lastPoll.Store(time.Now().UnixNano())
	return b
}

func (b *backend) PollEvents() []platform.Event {
	b.lastPoll.Store(time.Now().UnixNano())
	b.polls++
	if b.finished {
		return nil
	}
	b.resume <- struct{}{}
	evs, ok := <-b.yield
	if !ok {
		b.finished = true
		return nil
	}
	return evs
}

func (b *backend) ShouldClose() bool { return b.finished }

func (b *backend) Size() (int, int) { return b.w, b.h }

func (b *backend) NewTexture(w, h int) platform.Texture {
	return &texture{w: w, h: h, pix: make([]byte, w*h*4)}
}

func (b *backend) UploadTexture(t platform.Texture, rgba []byte) {
	copy(t.(*texture).pix, rgba)
}

// BeginFrame clears the frame, as the GLFW backend's glClear does.
func (b *backend) BeginFrame() {
	clear(b.frame.Pix)
	for i := 3; i < len(b.frame.Pix); i += 4 {
		b.frame.Pix[i] = 0xFF
	}
}

func (b *backend) Blit(t platform.Texture, x, y int) {
	tx := t.(*texture)
	for row := range tx.h {
		dy := y + row
		if dy < 0 || dy >= b.h {
			continue
		}
		x0, x1 := max(x, 0), min(x+tx.w, b.w)
		if x0 >= x1 {
			continue
		}
		src := tx.pix[(row*tx.w+x0-x)*4 : (row*tx.w+x1-x)*4]
		copy(b.frame.Pix[(dy*b.w+x0)*4:], src)
	}
}

func (b *backend) EndFrame() { b.frames++ }

func (b *backend) Destroy() {}

// save writes the last presented frame, or the part of it inside r, as a PNG.
func (b *backend) save(dir, name string, r image.Rectangle) error {
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	var img image.Image = b.frame
	if !r.Empty() {
		img = b.frame.SubImage(r)
	}
	return png.Encode(f, img)
}
