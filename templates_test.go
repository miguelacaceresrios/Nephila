package main

import "testing"

// Todas las plantillas de serie se leen bien y existen en los dos idiomas.
func TestBuiltinTemplates(t *testing.T) {
	ts, err := builtinTemplates()
	if err != nil {
		t.Fatal(err)
	}
	if len(ts) == 0 {
		t.Fatal("no hay plantillas de serie")
	}
	langs := map[string]map[string]bool{}
	for _, tpl := range ts {
		if langs[tpl.Name] == nil {
			langs[tpl.Name] = map[string]bool{}
		}
		langs[tpl.Name][tpl.Lang] = true
		if tpl.Body == "" {
			t.Errorf("%s/%s: cuerpo vacío", tpl.Lang, tpl.Name)
		}
	}
	for name, l := range langs {
		if !l["es"] || !l["en"] {
			t.Errorf("%s: falta en algún idioma (tiene %v)", name, l)
		}
	}
}

func TestParseTemplateErrores(t *testing.T) {
	casos := map[string]string{
		"sin frontmatter": "# hola\n",
		"sin cierre":      "---\nname: x\ntitle: X\n# hola\n",
		"sin title":       "---\nname: x\n---\n# hola\n",
	}
	for nombre, src := range casos {
		if _, err := parseTemplate([]byte(src)); err == nil {
			t.Errorf("%s: quería un error", nombre)
		}
	}
}
