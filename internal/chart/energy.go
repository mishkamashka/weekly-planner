// Package chart draws PNG charts for bot messages.
package chart

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Level is one step of the vertical scale, listed from lowest to highest.
type Level struct {
	Label string
	Color color.RGBA
}

// Series is one line. Values are level numbers starting at 1, 0 = no answer.
type Series struct {
	Name   string
	Color  color.RGBA
	Values []int
}

const (
	width, height = 1200, 800
	plotLeft      = 230
	plotRight     = 1160
	plotTop       = 150
	plotBottom    = 720

	lineRadius = 4.0
	// thinLineRadius is used when there are more than manyPoints points.
	thinLineRadius = 2.5
	manyPoints     = 45
	// seriesOffset keeps the lines apart when their levels are equal.
	seriesOffset = 26.0
)

var (
	surface       = color.RGBA{255, 255, 255, 255}
	textPrimary   = color.RGBA{0x19, 0x19, 0x19, 255}
	textSecondary = color.RGBA{0x66, 0x66, 0x66, 255}
)

// Energy draws ratings as a PNG. Every series has a value for each of the
// labels, an empty label is not drawn. Missing values leave a gap in the line.
func Energy(title string, levels []Level, labels []string, series []Series) ([]byte, error) {
	titleFace, err := newFace(gobold.TTF, 36)
	if err != nil {
		return nil, err
	}
	textFace, err := newFace(goregular.TTF, 26)
	if err != nil {
		return nil, err
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.NewUniform(surface), image.Point{}, draw.Src)

	drawText(img, titleFace, textPrimary, 40, 58, title)

	x := 40.0
	for _, s := range series {
		segment(img, x, 101, x+56, 101, lineRadius, s.Color)
		drawText(img, textFace, textPrimary, int(x)+72, 110, s.Name)
		x += 72 + float64(font.MeasureString(textFace, s.Name).Ceil()) + 48
	}

	band := float64(plotBottom-plotTop) / float64(len(levels))
	for i, l := range levels {
		top := plotBottom - int(float64(i+1)*band)
		rect := image.Rect(plotLeft, top, plotRight, plotBottom-int(float64(i)*band))
		draw.Draw(img, rect, image.NewUniform(mix(surface, l.Color, 0.14)), image.Point{}, draw.Src)
		draw.Draw(img, image.Rect(plotLeft, top, plotRight, top+2), image.NewUniform(surface), image.Point{}, draw.Src)

		center := float64(plotBottom) - (float64(i)+0.5)*band
		box(img, 50, center, 9, l.Color)
		drawText(img, textFace, textPrimary, 72, int(center)+9, l.Label)
	}

	slot := float64(plotRight-plotLeft) / float64(len(labels))
	pointX := func(i int) float64 { return plotLeft + (float64(i)+0.5)*slot }
	for i, name := range labels {
		w := font.MeasureString(textFace, name).Ceil()
		drawText(img, textFace, textSecondary, int(pointX(i))-w/2, plotBottom+44, name)
	}

	valueY := func(index, value int) float64 {
		offset := (float64(index) - float64(len(series)-1)/2) * seriesOffset
		return plotBottom - (float64(value)-0.5)*band + offset
	}
	radius := lineRadius
	if len(labels) > manyPoints {
		radius = thinLineRadius
	}
	for i, s := range series {
		for start := 0; start < len(s.Values); start++ {
			if s.Values[start] == 0 {
				continue
			}
			var xs, ys []float64
			end := start
			for ; end < len(s.Values) && s.Values[end] > 0; end++ {
				xs = append(xs, pointX(end))
				ys = append(ys, valueY(i, s.Values[end]))
			}
			curve(img, xs, ys, radius, s.Color)
			start = end
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func newFace(ttf []byte, size float64) (font.Face, error) {
	f, err := opentype.Parse(ttf)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
}

func drawText(img *image.RGBA, face font.Face, c color.RGBA, x, y int, text string) {
	d := font.Drawer{Dst: img, Src: image.NewUniform(c), Face: face, Dot: fixed.P(x, y)}
	d.DrawString(text)
}

// curve draws a smooth line through evenly spaced points. It never goes above
// or below the neighboring points, so it can't show a level that wasn't
// answered. A single point is drawn as a dot.
func curve(img *image.RGBA, xs, ys []float64, radius float64, c color.RGBA) {
	n := len(xs)
	if n == 1 {
		segment(img, xs[0], ys[0], xs[0], ys[0], 2.5*radius, c)
		return
	}

	// Slopes per step: flat at peaks, dips and ends, otherwise the harmonic
	// mean of both sides (monotone cubic interpolation).
	slopes := make([]float64, n)
	for i := 1; i < n-1; i++ {
		before, after := ys[i]-ys[i-1], ys[i+1]-ys[i]
		if before*after > 0 {
			slopes[i] = 2 * before * after / (before + after)
		}
	}

	const steps = 32
	px, py := xs[0], ys[0]
	for i := 0; i < n-1; i++ {
		for k := 1; k <= steps; k++ {
			t := float64(k) / steps
			t2, t3 := t*t, t*t*t
			x := xs[i] + (xs[i+1]-xs[i])*t
			y := (2*t3-3*t2+1)*ys[i] + (t3-2*t2+t)*slopes[i] +
				(3*t2-2*t3)*ys[i+1] + (t3-t2)*slopes[i+1]
			segment(img, px, py, x, y, radius, c)
			px, py = x, y
		}
	}
}

// segment draws an anti-aliased line with round ends; equal ends make a dot.
func segment(img *image.RGBA, x1, y1, x2, y2, radius float64, c color.RGBA) {
	dx, dy := x2-x1, y2-y1
	length2 := dx*dx + dy*dy
	fill(img, math.Min(x1, x2)-radius, math.Min(y1, y2)-radius, math.Max(x1, x2)+radius, math.Max(y1, y2)+radius, c,
		func(px, py float64) float64 {
			t := 0.0
			if length2 > 0 {
				t = math.Max(0, math.Min(1, ((px-x1)*dx+(py-y1)*dy)/length2))
			}
			return math.Hypot(px-x1-t*dx, py-y1-t*dy) - radius
		})
}

// box draws a square with the given half side.
func box(img *image.RGBA, x, y, half float64, c color.RGBA) {
	fill(img, x-half, y-half, x+half, y+half, c, func(px, py float64) float64 {
		return math.Max(math.Abs(px-x), math.Abs(py-y)) - half
	})
}

// fill colors the pixels whose distance to the shape's edge is negative and
// blends the ones on the edge.
func fill(img *image.RGBA, x1, y1, x2, y2 float64, c color.RGBA, distance func(x, y float64) float64) {
	r := image.Rect(int(x1)-1, int(y1)-1, int(x2)+2, int(y2)+2).Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a := 0.5 - distance(float64(x)+0.5, float64(y)+0.5); a > 0 {
				img.SetRGBA(x, y, mix(img.RGBAAt(x, y), c, math.Min(a, 1)))
			}
		}
	}
}

func mix(from, to color.RGBA, amount float64) color.RGBA {
	m := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a) + (float64(b)-float64(a))*amount))
	}
	return color.RGBA{m(from.R, to.R), m(from.G, to.G), m(from.B, to.B), 255}
}
