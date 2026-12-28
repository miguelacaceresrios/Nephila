package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// facts es lo que se puede saber de un repo mirando sus archivos. Con esto se
// completan plantillas y bloques, y se deciden las ideas.
type facts struct {
	Name, Owner, Description, License, Author, CI string
	Kind                                          string // plantilla sugerida
	Has                                           map[string]bool
}

var (
	remoteURL = regexp.MustCompile(`(?m)^\s*url\s*=\s*\S*github\.com[:/]([^/\s]+)/([^/\s]+?)(?:\.git)?/?\s*$`)
	copyright = regexp.MustCompile(`(?im)^\s*copyright\s*(?:\(c\)|©)?\s*[\d,\s-]*\s+(.+?)\s*$`)
)

func readSmall(path string) string {
	fi, err := os.Stat(path)
	if err != nil || fi.IsDir() || fi.Size() > 1<<20 {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

func readFacts(repo Repo) facts {
	at := func(parts ...string) string { return filepath.Join(append([]string{repo.Path}, parts...)...) }
	f := facts{Name: repo.Name, Has: map[string]bool{}}

	if m := remoteURL.FindStringSubmatch(readSmall(at(".git", "config"))); m != nil {
		f.Owner, f.Name = m[1], m[2]
	}

	for _, name := range []string{"LICENSE", "LICENSE.md", "LICENSE.txt"} {
		if text := readSmall(at(name)); text != "" {
			f.License = licenseName(text)
			f.Has["license"] = true
			if m := copyright.FindStringSubmatch(text); m != nil {
				f.Author = m[1]
			}
			break
		}
	}
	if f.Author == "" {
		f.Author = f.Owner
	}

	pkg := readSmall(at("package.json"))
	var manifest struct {
		Description string
		Bin         any
		Engines     map[string]string
	}
	_ = json.Unmarshal([]byte(pkg), &manifest)
	f.Description = manifest.Description

	flows, _ := filepath.Glob(at(".github", "workflows", "*.y*ml"))
	sort.Strings(flows)
	for _, flow := range flows {
		name := filepath.Base(flow)
		if f.CI == "" || strings.HasPrefix(strings.ToLower(name), "ci.") {
			f.CI = name
		}
	}
	f.Has["ci"] = f.CI != ""

	exists := func(patterns ...string) bool {
		for _, p := range patterns {
			if found, _ := filepath.Glob(at(p)); len(found) > 0 {
				return true
			}
		}
		return false
	}
	f.Has["docker"] = exists("docker-compose.y*ml", "compose.y*ml", "Dockerfile", "*/Dockerfile")
	f.Has["env"] = exists(".env.example", "*/.env.example")
	f.Has["tests"] = exists("tests", "test", "*_test.go", "*.Tests", "tests/*.Tests", "e2e", "*/tests")
	f.Has["images"] = exists("docs/*.png", "docs/*.webp", "docs/*.gif", "docs/*.jpg", "assets/*.png", "assets/*.gif", "assets/*.webp")

	code := pkg + readSmall(at("go.mod")) + readSmall(at("Cargo.toml")) + readSmall(at("pyproject.toml")) + readSmall(at("requirements.txt"))
	for _, p := range []string{"*.csproj", "*/*.csproj", "src/*/*.csproj"} {
		found, _ := filepath.Glob(at(p))
		for _, path := range found {
			code += readSmall(path)
		}
	}
	code = strings.ToLower(code)
	mentions := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(code, w) {
				return true
			}
		}
		return false
	}

	switch {
	case f.Owner != "" && strings.EqualFold(f.Owner, f.Name):
		f.Kind = "perfil"
	case mentions("discord"):
		f.Kind = "bot"
	case exists("project.godot", "ProjectSettings", "*.rbxl*", "default.project.json"):
		f.Kind = "juego"
	case mentions("bepinex", "stardewmodding", "smapi"):
		f.Kind = "mod"
	case manifest.Engines["vscode"] != "" || strings.Contains(readSmall(at("manifest.json")), `"manifest_version"`):
		f.Kind = "extension"
	case mentions("wails", "tauri", "electron", "usewpf", "avalonia", "usewindowsforms"):
		f.Kind = "escritorio"
	case mentions("microsoft.net.sdk.web", "astro", "next", "svelte", "vite", "express", "fastapi", "django") || f.Has["docker"]:
		f.Kind = "web"
	case manifest.Bin != nil || mentions("[[bin]]", "[project.scripts]", "<packastool>true") || exists("main.go", "cmd"):
		f.Kind = "cli"
	case mentions("[lib]", "<packageid>") || exists("go.mod", "pyproject.toml"):
		f.Kind = "libreria"
	default:
		f.Kind = "esencial"
	}
	return f
}

func licenseName(text string) string {
	upper := strings.ToUpper(text)
	for _, l := range [][2]string{
		{"MIT LICENSE", "MIT"}, {"APACHE LICENSE", "Apache 2.0"}, {"GNU AFFERO", "AGPL-3.0"},
		{"GNU LESSER", "LGPL"}, {"GNU GENERAL PUBLIC", "GPL"}, {"MOZILLA PUBLIC", "MPL-2.0"},
	} {
		if strings.Contains(upper, l[0]) {
			return l[1]
		}
	}
	if strings.Contains(upper, "PERMISSION IS HEREBY GRANTED, FREE OF CHARGE") {
		return "MIT"
	}
	return "LICENSE"
}

// fill completa las {{marcas}}. Lo que no se sabe queda como un texto que se
// nota, nunca con un dato inventado.
func (f facts) fill(text, lang string) string {
	or := func(value, es, en string) string {
		switch {
		case value != "":
			return value
		case lang == "en":
			return en
		}
		return es
	}
	return strings.NewReplacer(
		"{{repo.name}}", f.Name,
		"{{repo.owner}}", or(f.Owner, "TU-USUARIO", "YOUR-USER"),
		"{{repo.description}}", or(f.Description, "Qué hace y para quién, en una frase.", "What it does and for whom, in one sentence."),
		"{{license.name}}", or(f.License, "Licencia por definir", "License to be decided"),
		"{{author}}", or(f.Author, "TU NOMBRE", "YOUR NAME"),
		"{{ci.file}}", or(f.CI, "ci.yml", "ci.yml"),
		"{{year}}", strconv.Itoa(time.Now().Year()),
	).Replace(text)
}
