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
	Square bool // square markers instead of round ones
	Values [7]int
}

const (
	width, height = 1200, 800
	plotLeft      = 230
	plotRight     = 1160
	plotTop       = 150
	plotBottom    = 720

	lineRadius   = 3.0
	markerRadius = 11.0
	ringWidth    = 4.0
	// seriesOffset keeps the lines apart when their levels are equal.
	seriesOffset = 26.0
)

var (
	surface       = color.RGBA{255, 255, 255, 255}
	textPrimary   = color.RGBA{0x19, 0x19, 0x19, 255}
	textSecondary = color.RGBA{0x66, 0x66, 0x66, 255}
	dayNames      = [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
)

// EnergyWeek draws a week of ratings as a PNG. Days without an answer leave a
// gap in the line.
func EnergyWeek(title string, levels []Level, series []Series) ([]byte, error) {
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
		marker(img, x+28, 101, s)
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

	slot := float64(plotRight-plotLeft) / 7
	dayX := func(day int) float64 { return plotLeft + (float64(day)+0.5)*slot }
	for i, name := range dayNames {
		w := font.MeasureString(textFace, name).Ceil()
		drawText(img, textFace, textSecondary, int(dayX(i))-w/2, plotBottom+44, name)
	}

	valueY := func(index, value int) float64 {
		offset := (float64(index) - float64(len(series)-1)/2) * seriesOffset
		return plotBottom - (float64(value)-0.5)*band + offset
	}
	for i, s := range series {
		for d := 1; d < 7; d++ {
			if s.Values[d-1] > 0 && s.Values[d] > 0 {
				segment(img, dayX(d-1), valueY(i, s.Values[d-1]), dayX(d), valueY(i, s.Values[d]), lineRadius, s.Color)
			}
		}
	}
	for i, s := range series {
		for d, v := range s.Values {
			if v > 0 {
				marker(img, dayX(d), valueY(i, v), s)
			}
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

func marker(img *image.RGBA, x, y float64, s Series) {
	if s.Square {
		box(img, x, y, markerRadius+ringWidth-1, surface)
		box(img, x, y, markerRadius-1, s.Color)
		return
	}
	segment(img, x, y, x, y, markerRadius+ringWidth, surface)
	segment(img, x, y, x, y, markerRadius, s.Color)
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
