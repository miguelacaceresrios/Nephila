package main

import (
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Banner es la cabecera en SVG que Nephila dibuja para un README.
type Banner struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Style    string `json:"style"` // hilo, bloques o terminal
	Color    string `json:"color"` // #rrggbb: el fondo
}

const (
	bannerFile = "assets/readme-banner.svg"
	bannerMark = "<!-- Hecho con Nephila -->"
)

var (
	hexColor        = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	errForeignFile  = errors.New(bannerFile + " ya existe y no lo hizo Nephila: no lo reemplazo")
	errBannerFields = errors.New("el banner necesita un título, un estilo conocido y un color #rrggbb")
)

func (b Banner) svg() (string, error) {
	b.Title, b.Subtitle = strings.TrimSpace(b.Title), strings.TrimSpace(b.Subtitle)
	if b.Title == "" || utf8.RuneCountInString(b.Title) > 60 || utf8.RuneCountInString(b.Subtitle) > 120 || !hexColor.MatchString(b.Color) {
		return "", errBannerFields
	}

	// Texto oscuro o claro según el fondo, para que siempre se lea.
	var r, g, bl int
	fmt.Sscanf(b.Color, "#%02x%02x%02x", &r, &g, &bl)
	ink := "#ffffff"
	if (299*r+587*g+114*bl)/1000 > 150 {
		ink = "#1b1f24"
	}

	const width, left = 1200, 72
	size := fitText(b.Title, 84, 700)
	sub := fitText(b.Subtitle, 30, 700)
	font := `'Segoe UI', system-ui, -apple-system, 'Helvetica Neue', Arial, sans-serif`
	art := ""

	switch b.Style {
	case "hilo":
		// Telaraña: radios desde la esquina y anillos que los unen.
		points := func(d float64) [][2]float64 {
			var out [][2]float64
			for _, a := range [][2]float64{{-1, 0}, {-0.966, 0.259}, {-0.866, 0.5}, {-0.707, 0.707}, {-0.5, 0.866}, {-0.259, 0.966}, {0, 1}} {
				out = append(out, [2]float64{width + a[0]*d, a[1] * d})
			}
			return out
		}
		var path strings.Builder
		for _, p := range points(460) {
			fmt.Fprintf(&path, "M%d 0L%.0f %.0f", width, p[0], p[1])
		}
		for d := 80.0; d <= 440; d += 60 {
			ps := points(d)
			fmt.Fprintf(&path, "M%.0f %.0f", ps[0][0], ps[0][1])
			for i := 1; i < len(ps); i++ {
				// El hilo cuelga un poco hacia el centro.
				mx, my := (ps[i-1][0]+ps[i][0])/2, (ps[i-1][1]+ps[i][1])/2
				fmt.Fprintf(&path, "Q%.0f %.0f %.0f %.0f", mx+(width-mx)*.1, my*.9, ps[i][0], ps[i][1])
			}
		}
		art = fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-width="1.5" opacity=".45"/>`, path.String(), ink)
	case "bloques":
		// Cubos isométricos apilados.
		var out strings.Builder
		for _, c := range [][2]int{{1000, 60}, {940, 164}, {1060, 164}} {
			x, y := c[0], c[1]
			fmt.Fprintf(&out, `<path d="M%d %dl60 34-60 34-60-34z" opacity=".9"/><path d="M%d %dl60 34v66l-60-34z" opacity=".5"/><path d="M%d %dl-60 34v66l60-34z" opacity=".25"/>`,
				x, y, x-60, y+34, x+60, y+34)
		}
		art = fmt.Sprintf(`<g fill="%s">%s</g>`, ink, out.String())
	case "terminal":
		font = `ui-monospace, 'Cascadia Code', Consolas, Menlo, monospace`
		size = fitText(b.Title, 72, 980*3/4)
		sub = fitText(b.Subtitle, 26, 980*3/4)
		art = fmt.Sprintf(`<rect x="24" y="24" width="1152" height="272" rx="12" fill="none" stroke="%s" stroke-width="2" opacity=".5"/><path d="M24 68H1176" stroke="%s" stroke-width="2" opacity=".5"/>`+
			`<rect x="%d" y="%d" width="%d" height="%d" fill="%s" opacity=".8"/>`, ink, ink, left, 246, 18, 26, ink)
	default:
		return "", errBannerFields
	}

	titleY, subY := 160, 214
	if b.Style == "terminal" {
		titleY, subY = 158, 210
	} else if b.Subtitle == "" {
		titleY = 186
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d 320" role="img" aria-label="%s">
%s
<rect width="%d" height="320" fill="%s"/>
%s
<g fill="%s" font-family="%s">
<text x="%d" y="%d" font-size="%d" font-weight="700">%s</text>
<text x="%d" y="%d" font-size="%d" opacity=".85">%s</text>
</g>
</svg>
`, width, html.EscapeString(b.Title), bannerMark, width, b.Color, art, ink, font,
		left, titleY, size, html.EscapeString(b.Title), left, subY, sub, html.EscapeString(b.Subtitle)), nil
}

// fitText baja el tamaño de la letra hasta que el texto cabe en width.
func fitText(text string, size, width int) int {
	if n := utf8.RuneCountInString(text); n > 0 {
		size = min(size, width*100/(n*56))
	}
	return max(size, 14)
}

// saveBanner lo escribe en el repo. Solo se llama cuando el usuario lo pide, y
// solo reemplaza un banner que también hizo Nephila.
func saveBanner(repo Repo, b Banner) (string, error) {
	svg, err := b.svg()
	if err != nil {
		return "", err
	}
	path := filepath.Join(repo.Path, filepath.FromSlash(bannerFile))
	if old, err := os.ReadFile(path); err == nil && !strings.Contains(string(old), bannerMark) {
		return "", errForeignFile
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return bannerFile, os.WriteFile(path, []byte(svg), 0o644)
}
