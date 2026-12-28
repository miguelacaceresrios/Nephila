// icongen dibuja el ícono de Nephila: un canal de la app con un README dentro
// (título y líneas) y, abajo, la curva celeste de la barra. Se dibuja por
// geometría (sin SVG ni dependencias), cada tamaño por separado: a 16 px los
// trazos se engrosan y sobra una línea, en vez de achicar un PNG grande.
//
//	go run ./tools/icongen   # assets/nephila.ico y assets/nephila.png
//
// assets/nephila.svg es el mismo dibujo a mano, para el favicon y los docs:
// si se cambia uno, cambiar el otro.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

type pt struct{ x, y float64 }

// Los colores de frontend/src/app.css.
var (
	accent     = [3]float64{0x34, 0xB6, 0xE4}
	accentDark = [3]float64{0x1F, 0x93, 0xC4}
	paper      = [3]float64{0xFF, 0xFF, 0xFF}
	ink        = [3]float64{0x4D, 0x54, 0x5C}
	line       = [3]float64{0xC4, 0xCA, 0xD0}
)

func main() {
	sizes := []int{16, 20, 24, 32, 40, 48, 64, 128, 256}
	var pngs [][]byte
	for _, s := range sizes {
		pngs = append(pngs, encodePNG(draw(s)))
	}
	must(os.MkdirAll("assets", 0o755))
	must(os.WriteFile("assets/nephila.png", pngs[len(pngs)-1], 0o644))
	must(os.WriteFile("assets/nephila.ico", ico(sizes, pngs), 0o644))
	fmt.Println("assets/nephila.ico y assets/nephila.png")
}

// draw dibuja el ícono a size×size con 4×4 muestras por píxel.
func draw(size int) *image.NRGBA {
	const ss = 4
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	px := 1 / float64(size)

	small := size <= 24

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var r, g, b, a float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					p := pt{(float64(x) + (float64(sx)+0.5)/ss) * px, (float64(y) + (float64(sy)+0.5)/ss) * px}
					c, in := sample(p, px, small)
					if !in {
						continue
					}
					r, g, b, a = r+c[0], g+c[1], b+c[2], a+1
				}
			}
			if a == 0 {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(r / a), G: uint8(g / a), B: uint8(b / a),
				A: uint8(math.Round(255 * a / ss / ss)),
			})
		}
	}
	return img
}

// sample devuelve el color en p y si p cae dentro del ícono.
func sample(p pt, px float64, small bool) ([3]float64, bool) {
	edge := roundedRect(p, 0.04, 0.22)
	if edge > 0 {
		return [3]float64{}, false
	}
	blue := mix(accent, accentDark, p.y)
	if edge > -math.Max(0.05, 1.2*px) || p.y > wave(p.x) {
		return blue, true
	}
	if segDist(p, pt{0.27, 0.30}, pt{0.58, 0.30}) <= math.Max(0.045, 0.9*px) {
		return ink, true
	}
	w := math.Max(0.026, 0.6*px)
	if segDist(p, pt{0.25, 0.46}, pt{0.75, 0.46}) <= w {
		return line, true
	}
	if !small && segDist(p, pt{0.25, 0.58}, pt{0.60, 0.58}) <= w {
		return line, true
	}
	return paper, true
}

// wave es la curva de la barra de abajo: alta en los lados y plana en el centro.
func wave(x float64) float64 {
	t := math.Min(1, math.Min(x, 1-x)/0.36)
	return 0.66 + 0.11*t*t*(3-2*t)
}

func mix(a, b [3]float64, t float64) [3]float64 {
	for i := range a {
		a[i] += (b[i] - a[i]) * t
	}
	return a
}

// roundedRect es la distancia con signo al cuadrado redondeado (inset en
// cada borde, radio rad): negativa adentro.
func roundedRect(p pt, inset, rad float64) float64 {
	h := 0.5 - inset - rad
	qx := math.Abs(p.x-0.5) - h
	qy := math.Abs(p.y-0.5) - h
	return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - rad
}

func dist(a, b pt) float64 { return math.Hypot(a.x-b.x, a.y-b.y) }

func segDist(p, a, b pt) float64 {
	dx, dy := b.x-a.x, b.y-a.y
	t := ((p.x-a.x)*dx + (p.y-a.y)*dy) / (dx*dx + dy*dy)
	t = math.Max(0, math.Min(1, t))
	return dist(p, pt{a.x + t*dx, a.y + t*dy})
}

func encodePNG(img image.Image) []byte {
	var b bytes.Buffer
	must(png.Encode(&b, img))
	return b.Bytes()
}

// ico arma un .ico con cada tamaño guardado como PNG (Windows Vista en adelante).
func ico(sizes []int, pngs [][]byte) []byte {
	var b bytes.Buffer
	le := binary.LittleEndian
	must(binary.Write(&b, le, [3]uint16{0, 1, uint16(len(sizes))}))
	offset := 6 + 16*len(sizes)
	for i, s := range sizes {
		dim := uint8(s)
		if s >= 256 {
			dim = 0 // 0 significa 256
		}
		must(binary.Write(&b, le, struct {
			W, H, Colors, Reserved uint8
			Planes, BPP            uint16
			Size, Offset           uint32
		}{dim, dim, 0, 0, 1, 32, uint32(len(pngs[i])), uint32(offset)}))
		offset += len(pngs[i])
	}
	for _, p := range pngs {
		b.Write(p)
	}
	return b.Bytes()
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "icongen:", err)
		os.Exit(1)
	}
}
