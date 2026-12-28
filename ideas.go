package main

import (
	"regexp"
	"strings"
)

// Idea es algo que le falta al README según lo que hay en el repo. Si trae un
// bloque, se puede insertar de una vez.
type Idea struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Block string `json:"block,omitempty"`
}

var (
	reFence    = regexp.MustCompile("(?s)```.*?```")
	reComment  = regexp.MustCompile(`(?s)<!--.*?-->`)
	reImage    = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)|<img[^>]+src="([^"]+)"`)
	reHeading  = regexp.MustCompile(`(?m)^#{1,3}\s+(.+)$`)
	reProse    = regexp.MustCompile(`(?m)^[\p{L}*_"«¿¡].{25,}$`)
	reGuide    = regexp.MustCompile(`Qué hace y para quién, en una frase\.|What it does and for whom, in one sentence\.|TU-USUARIO|YOUR-USER|TU NOMBRE|YOUR NAME`)
	badgeHosts = []string{"badge", "shields.io"}
)

func ideasFor(f facts, markdown string) []Idea {
	bare := reComment.ReplaceAllString(reFence.ReplaceAllString(markdown, ""), "")
	lower := strings.ToLower(markdown)
	var headings []string
	for _, m := range reHeading.FindAllStringSubmatch(bare, -1) {
		headings = append(headings, strings.ToLower(m[1]))
	}
	section := func(words ...string) bool {
		for _, h := range headings {
			for _, w := range words {
				if strings.Contains(h, w) {
					return true
				}
			}
		}
		return false
	}
	screenshot, badge := false, false
	for _, m := range reImage.FindAllStringSubmatch(bare, -1) {
		src := strings.ToLower(m[1] + m[2])
		isBadge := false
		for _, h := range badgeHosts {
			isBadge = isBadge || strings.Contains(src, h)
		}
		badge = badge || isBadge
		if !isBadge && !strings.Contains(src, "banner") && !strings.Contains(src, "icon") && !strings.Contains(src, "logo") {
			screenshot = true
		}
	}

	out := []Idea{}
	add := func(when bool, id, text, block string) {
		if when {
			out = append(out, Idea{ID: id, Text: text, Block: block})
		}
	}

	add(reGuide.MatchString(markdown), "marcas", "Quedan textos de la plantilla sin cambiar.", "")
	add(!reProse.MatchString(bare), "descripcion", "Falta una frase que diga qué hace el proyecto y para quién.", "")
	if f.Kind != "libreria" && f.Kind != "perfil" {
		if f.Has["images"] {
			add(!screenshot, "captura", "El repo tiene imágenes, pero el README no muestra ninguna.", "captura")
		} else {
			add(!screenshot, "captura", "Una captura o un GIF explica más que tres párrafos.", "captura")
		}
	}
	add(f.Has["ci"] && !badge, "insignia-ci", "Tienes CI y no se nota: la insignia muestra que las pruebas pasan.", "insignia-ci")
	add(f.Has["docker"] && !strings.Contains(lower, "docker"), "docker", "El repo tiene Docker y el README no dice cómo levantarlo.", "instalacion")
	add(f.Has["env"] && !strings.Contains(lower, ".env"), "variables", "Hay un .env.example sin explicar.", "variables")
	add(f.Has["tests"] && !section("prueba", "test"), "pruebas", "Hay pruebas y el README no cuenta qué comprueban.", "pruebas")
	add(f.Has["license"] && !section("licen"), "licencia", "Hay una licencia sin mencionar.", "licencia")
	add(!f.Has["license"] && f.Kind != "perfil", "sin-licencia", "El repo no tiene licencia: sin ella, nadie más puede usar el código legalmente.", "")
	add(f.Kind != "perfil" && !section("decisi", "decision", "arquitect", "architect", "cómo funciona", "how it works", "difícil"), "decisiones",
		"Cuenta una decisión difícil y por qué la tomaste. Es lo que más lee quien evalúa tu trabajo.", "decisiones")
	return out
}
