package main

import (
	_ "embed"
	"fmt"

	"gopkg.in/yaml.v3"
)

// Los bloques son piezas sueltas que se insertan donde está el cursor.
//
//go:embed blocks.yaml
var blocksYAML []byte

type Block struct {
	ID    string `json:"id"`
	Group string `json:"group"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func blocksFor(lang string, f facts) ([]Block, error) {
	type text struct{ Title, Body string }
	var groups []struct {
		Group  map[string]string
		Blocks []struct {
			ID     string
			ES, EN text
		}
	}
	if err := yaml.Unmarshal(blocksYAML, &groups); err != nil {
		return nil, err
	}
	var out []Block
	for _, g := range groups {
		for _, b := range g.Blocks {
			t := b.ES
			if lang == "en" {
				t = b.EN
			}
			if t.Title == "" || t.Body == "" {
				return nil, fmt.Errorf("bloque %s: falta el texto en %s", b.ID, lang)
			}
			out = append(out, Block{ID: b.ID, Group: g.Group[lang], Title: t.Title, Body: f.fill(t.Body, lang)})
		}
	}
	return out, nil
}
