package common

import (
	"fmt"

	"github.com/jupiterrider/purego-sdl3/sdl"
)

type Rect struct {
	X, Y, W, H int32
}

func NewRect(x, y, w, h int32) Rect {
	return Rect{X: x, Y: y, W: w, H: h}
}

func (r *Rect) String() string {
	return fmt.Sprintf("<Rect x=%d y=%d w=%d h=%d>", r.X, r.Y, r.W, r.H)
}

func (r *Rect) X2() int32 {
	return r.X + r.W
}

func (r *Rect) Y2() int32 {
	return r.Y + r.H
}

func (r *Rect) Grow(n int32) Rect {
	return NewRect(r.X-n, r.Y-n, r.W+n*2, r.H+n*2)
}

func (r *Rect) ToSDLFRect() *sdl.FRect {
	return &sdl.FRect{X: float32(r.X), Y: float32(r.Y), W: float32(r.W), H: float32(r.H)}
}

type RectF struct {
	X, Y, W, H float64
}

func NewRectF(x, y, w, h float64) RectF {
	return RectF{X: x, Y: y, W: w, H: h}
}

func (r *RectF) String() string {
	return fmt.Sprintf("<RectF x=%f y=%f w=%f h=%f>", r.X, r.Y, r.W, r.H)
}

func (r *RectF) X2() float64 {
	return r.X + r.W
}

func (r *RectF) Y2() float64 {
	return r.Y + r.H
}

func (r *RectF) Grow(n float64) RectF {
	return NewRectF(r.X-n, r.Y-n, r.W+n*2, r.H+n*2)
}

func (r *RectF) ToSDL() *sdl.Rect {
	return &sdl.Rect{
		X: int32(r.X),
		Y: int32(r.Y),
		W: int32(r.W),
		H: int32(r.H),
	}
}
