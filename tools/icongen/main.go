// icongen dibuja el ícono de Nephila: una telaraña blanca sobre un cuadrado
// dorado de esquinas redondeadas, con la araña al centro. Se dibuja por
// geometría (sin SVG ni dependencias), cada tamaño por separado: a 16 px los
// hilos se engrosan y sobra un anillo, en vez de achicar un PNG grande.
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

var (
	goldLight = [3]float64{0xE8, 0xB8, 0x3E}
	goldDark  = [3]float64{0xB0, 0x80, 0x10}
	silk      = [3]float64{0xFF, 0xFF, 0xFF}
	spider    = [3]float64{0x3A, 0x2A, 0x0E}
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

	// Grosor del hilo: proporcional, pero nunca menos de ~1,1 píxeles.
	w := math.Max(0.036, 1.1*px)
	rings := []float64{0.14, 0.25, 0.36}
	if size <= 24 {
		rings = []float64{0.19, 0.36}
	}
	const spokeR = 0.37
	dotR := math.Max(0.062, 1.6*px)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var r, g, b, a float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					p := pt{(float64(x) + (float64(sx)+0.5)/ss) * px, (float64(y) + (float64(sy)+0.5)/ss) * px}
					c, in := sample(p, w, rings, spokeR, dotR)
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
func sample(p pt, w float64, rings []float64, spokeR, dotR float64) ([3]float64, bool) {
	if roundedRect(p, 0.04, 0.22) > 0 {
		return [3]float64{}, false
	}
	c := pt{0.5, 0.5}
	if dist(p, c) <= dotR {
		return spider, true
	}
	// Ocho radios, y anillos poligonales entre ellos (como una tela real).
	for k := 0; k < 8; k++ {
		if segDist(p, c, polar(c, spokeR, k)) <= w/2 {
			return silk, true
		}
	}
	for _, rr := range rings {
		for k := 0; k < 8; k++ {
			if segDist(p, polar(c, rr, k), polar(c, rr, k+1)) <= w/2 {
				return silk, true
			}
		}
	}
	// Degradé dorado en diagonal.
	t := math.Max(0, math.Min(1, (p.x+p.y)/2))
	var bg [3]float64
	for i := range bg {
		bg[i] = goldLight[i] + (goldDark[i]-goldLight[i])*t
	}
	return bg, true
}

func polar(c pt, r float64, k int) pt {
	a := float64(k)*math.Pi/4 - math.Pi/2
	return pt{c.x + r*math.Cos(a), c.y + r*math.Sin(a)}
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
