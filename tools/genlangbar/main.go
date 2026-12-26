// Command genlangbar generates the Light/Dark SVG language switcher badges and
// localized website CTA buttons for Ghostline's 14 READMEs, and updates the
// language switcher block between markers in every README.
//
//	go run ./tools/genlangbar
package main

import (
	"bytes"
	"flag"
	"fmt"
	"html"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

const (
	markStart = "<!-- languages:start · go run ./tools/genlangbar -->"
	markEnd   = "<!-- languages:end -->"
	badgeH    = 32
	rowSize   = 7
	ctaH      = 38
)

type readmeEntry struct {
	Lang    string
	File    string
	Name    string
	CTAText string
}

var readmes = []readmeEntry{
	// Row 1
	{Lang: "en", File: "README.md", Name: "English", CTAText: "Website & Download"},
	{Lang: "vi", File: "README.vi.md", Name: "Tiếng Việt", CTAText: "Trang chủ & Tải về"},
	{Lang: "zh", File: "readme/README.zh.md", Name: "简体中文", CTAText: "官网与下载"},
	{Lang: "zh-TW", File: "readme/README.zh-TW.md", Name: "繁體中文", CTAText: "官網與下載"},
	{Lang: "es", File: "readme/README.es.md", Name: "Español", CTAText: "Sitio web y Descarga"},
	{Lang: "de", File: "readme/README.de.md", Name: "Deutsch", CTAText: "Website & Download"},
	{Lang: "ja", File: "readme/README.ja.md", Name: "日本語", CTAText: "公式サイト・ダウンロード"},
	// Row 2
	{Lang: "ko", File: "readme/README.ko.md", Name: "한국어", CTAText: "웹사이트 및 다운로드"},
	{Lang: "fr", File: "readme/README.fr.md", Name: "Français", CTAText: "Site web & Téléchargement"},
	{Lang: "ru", File: "readme/README.ru.md", Name: "Русский", CTAText: "Сайт и загрузка"},
	{Lang: "tr", File: "readme/README.tr.md", Name: "Türkçe", CTAText: "Web Sitesi ve İndir"},
	{Lang: "pt-BR", File: "readme/README.pt-BR.md", Name: "Português (Brasil)", CTAText: "Site e Download"},
	{Lang: "uk", File: "readme/README.uk.md", Name: "Українська", CTAText: "Сайт і завантаження"},
	{Lang: "ar", File: "readme/README.ar.md", Name: "العربية", CTAText: "الموقع والتنزيل"},
}

type palette struct {
	activeTop    string
	activeBot    string
	border       string
	accentBorder string
	inkActive    string
	inkIdle      string
	accent       string
	ringIdle     string
	dotIdle      string
	innerLight   string
	innerOpacity string
	ctaTop       string
	ctaBot       string
	ctaInk       string
}

var palettes = map[string]palette{
	"light": {
		activeTop:    "#ecfdf5",
		activeBot:    "#d1fae5",
		border:       "#d0d7de",
		accentBorder: "#10b981",
		inkActive:    "#065f46",
		inkIdle:      "#424a53",
		accent:       "#059669",
		ringIdle:     "#8c959f",
		dotIdle:      "#6e7781",
		innerLight:   "#ffffff",
		innerOpacity: "0.75",
		ctaTop:       "#059669",
		ctaBot:       "#047857",
		ctaInk:       "#ffffff",
	},
	"dark": {
		activeTop:    "#0e2920",
		activeBot:    "#081a14",
		border:       "#30363d",
		accentBorder: "#00ffa3",
		inkActive:    "#e6fff6",
		inkIdle:      "#b8c4ce",
		accent:       "#00ffa3",
		ringIdle:     "#6e7681",
		dotIdle:      "#8b949e",
		innerLight:   "#00ffa3",
		innerOpacity: "0.14",
		ctaTop:       "#0c2920",
		ctaBot:       "#071914",
		ctaInk:       "#00ffa3",
	},
}

func badgeRelPath(lang, state, theme string) string {
	return fmt.Sprintf("docs/images/languages/%s-%s-%s.svg", lang, state, theme)
}

func ctaRelPath(lang, theme string) string {
	return fmt.Sprintf("docs/images/website/%s-%s.svg", lang, theme)
}

func readmeHref(fromFile, targetFile string) string {
	if fromFile == targetFile {
		return "#ghostline"
	}
	fromDir := filepath.ToSlash(filepath.Dir(fromFile))
	if fromDir == "." {
		fromDir = ""
	}
	targetDir := filepath.ToSlash(filepath.Dir(targetFile))
	if targetDir == "." {
		targetDir = ""
	}
	if fromDir == targetDir {
		return filepath.Base(targetFile)
	}
	if fromDir == "" {
		return targetFile
	}
	depth := strings.Count(fromDir, "/") + 1
	return strings.Repeat("../", depth) + targetFile
}

func upPrefix(file string) string {
	dir := filepath.ToSlash(filepath.Dir(file))
	if dir == "." || dir == "" {
		return ""
	}
	return strings.Repeat("../", strings.Count(dir, "/")+1)
}

func readmeBlock(currentLang string) string {
	var current readmeEntry
	found := false
	for _, r := range readmes {
		if r.Lang == currentLang {
			current = r
			found = true
			break
		}
	}
	if !found {
		panic("unknown language: " + currentLang)
	}
	up := upPrefix(current.File)
	var rows []string
	for i := 0; i < len(readmes); i += rowSize {
		end := i + rowSize
		if end > len(readmes) {
			end = len(readmes)
		}
		var links []string
		for _, r := range readmes[i:end] {
			state := "inactive"
			if r.Lang == currentLang {
				state = "active"
			}
			href := readmeHref(current.File, r.File)
			dark := up + badgeRelPath(r.Lang, state, "dark")
			light := up + badgeRelPath(r.Lang, state, "light")
			links = append(links, fmt.Sprintf(
				`  <a href="%s"><picture><source media="(prefers-color-scheme: dark)" srcset="%s"><img src="%s" alt="%s" height="%d"></picture></a>`,
				href, dark, light, html.EscapeString(r.Name), badgeH,
			))
		}
		rows = append(rows, strings.Join(links, "\n"))
	}
	return strings.Join([]string{
		markStart,
		`<p align="center">`,
		strings.Join(rows, "\n  <br>\n"),
		`</p>`,
		markEnd,
	}, "\n")
}

// estimateTextWidth computes a conservative pixel width across Latin, Cyrillic,
// CJK, Hangul, and Arabic scripts so GitHub's sandboxed SVG renderer never clips.
func estimateTextWidth(s string, fontSize float64) float64 {
	var w float64
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Han, r), unicode.Is(unicode.Hiragana, r), unicode.Is(unicode.Katakana, r), unicode.Is(unicode.Hangul, r):
			w += fontSize * 1.04
		case unicode.Is(unicode.Arabic, r):
			w += fontSize * 0.62
		case r == ' ':
			w += fontSize * 0.34
		case r == '(' || r == ')' || r == 'i' || r == 'l' || r == 'I' || r == 'ı' || r == 'í' || r == 'ì' || r == 'ị' || r == '·' || r == '・':
			w += fontSize * 0.38
		case unicode.IsUpper(r):
			w += fontSize * 0.70
		case r == 'm' || r == 'w' || r == 'M' || r == 'W' || r == 'ш' || r == 'щ' || r == 'ж' || r == 'ю':
			w += fontSize * 0.84
		default:
			w += fontSize * 0.60
		}
	}
	return math.Ceil(w)
}

func renderLangBadge(entry readmeEntry, active bool, theme string) string {
	p := palettes[theme]
	fontSize := 12.5
	textW := estimateTextWidth(entry.Name, fontSize)
	const (
		iconCX = 14.0
		iconCY = 15.0
		textX  = 25.0
		padR   = 13.0
		indW   = 18.0
		indH   = 2.6
		indY   = 27.6
	)
	w := int(math.Ceil(textX + textW + padR))
	if w < 72 {
		w = 72
	}
	indX := (float64(w) - indW) / 2.0
	fontFamily := `-apple-system,BlinkMacSystemFont,'Segoe UI','PingFang SC','PingFang TC','Hiragino Sans','Apple SD Gothic Neo','Noto Sans Arabic',sans-serif`
	gradID := fmt.Sprintf("bg-%s-%s", entry.Lang, theme)

	var b bytes.Buffer
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`,
		w, badgeH, w, badgeH, html.EscapeString(entry.Name))
	b.WriteByte('\n')

	if active {
		fmt.Fprintf(&b, `  <defs><linearGradient id="%s" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></linearGradient></defs>`+"\n",
			gradID, p.activeTop, p.activeBot)
		fmt.Fprintf(&b, `  <rect x="0.75" y="0.75" width="%.2f" height="%.2f" rx="7" fill="url(#%s)" stroke="%s" stroke-width="1.2"/>`+"\n",
			float64(w)-1.5, float64(badgeH)-1.5, gradID, p.accentBorder)
		fmt.Fprintf(&b, `  <rect x="1.75" y="1.75" width="%.2f" height="%.2f" rx="6" fill="none" stroke="%s" stroke-opacity="%s" stroke-width="0.8"/>`+"\n",
			float64(w)-3.5, float64(badgeH)-3.5, p.innerLight, p.innerOpacity)
		// Ghostline ring + dot icon
		fmt.Fprintf(&b, `  <circle cx="%.1f" cy="%.1f" r="4.8" fill="none" stroke="%s" stroke-width="1.5"/>`+"\n", iconCX, iconCY, p.accent)
		fmt.Fprintf(&b, `  <circle cx="%.1f" cy="%.1f" r="1.7" fill="%s"/>`+"\n", iconCX, iconCY, p.accent)
		// Bottom emerald accent bar
		fmt.Fprintf(&b, `  <rect x="%.2f" y="%.1f" width="%.1f" height="%.1f" rx="1.3" fill="%s"/>`+"\n", indX, indY, indW, indH, p.accent)
		fmt.Fprintf(&b, `  <text x="%.1f" y="19.5" fill="%s" font-family="%s" font-size="%.1f" font-weight="600">%s</text>`+"\n",
			textX, p.inkActive, fontFamily, fontSize, html.EscapeString(entry.Name))
	} else {
		// Subtle ghost tab with bottom baseline (BD-1 style)
		fmt.Fprintf(&b, `  <line x1="6" y1="30.5" x2="%d" y2="30.5" stroke="%s" stroke-width="1" stroke-opacity="0.75"/>`+"\n", w-6, p.border)
		fmt.Fprintf(&b, `  <circle cx="%.1f" cy="%.1f" r="4.5" fill="none" stroke="%s" stroke-width="1.2" stroke-opacity="0.75"/>`+"\n", iconCX, iconCY, p.ringIdle)
		fmt.Fprintf(&b, `  <circle cx="%.1f" cy="%.1f" r="1.4" fill="%s" fill-opacity="0.75"/>`+"\n", iconCX, iconCY, p.dotIdle)
		fmt.Fprintf(&b, `  <text x="%.1f" y="19.5" fill="%s" font-family="%s" font-size="%.1f" font-weight="500">%s</text>`+"\n",
			textX, p.inkIdle, fontFamily, fontSize, html.EscapeString(entry.Name))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func renderCTAButton(entry readmeEntry, theme string) string {
	p := palettes[theme]
	fontSize := 13.5
	textW := estimateTextWidth(entry.CTAText, fontSize)
	const (
		iconCX = 20.0
		iconCY = 19.0
		textX  = 34.0
		arrowW = 18.0
		padR   = 16.0
	)
	w := int(math.Ceil(textX + textW + arrowW + padR))
	if w < 168 {
		w = 168
	}
	arrowX := float64(w) - 20.0
	fontFamily := `-apple-system,BlinkMacSystemFont,'Segoe UI','PingFang SC','PingFang TC','Hiragino Sans','Apple SD Gothic Neo','Noto Sans Arabic',sans-serif`
	gradID := fmt.Sprintf("cta-%s-%s", entry.Lang, theme)
	strokeCol := p.accentBorder
	if theme == "light" {
		strokeCol = "#047857"
	}

	var b bytes.Buffer
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`,
		w, ctaH, w, ctaH, html.EscapeString(entry.CTAText))
	b.WriteByte('\n')
	fmt.Fprintf(&b, `  <defs><linearGradient id="%s" x1="0" y1="0" x2="1" y2="1"><stop offset="0%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></linearGradient></defs>`+"\n",
		gradID, p.ctaTop, p.ctaBot)
	fmt.Fprintf(&b, `  <rect x="0.75" y="0.75" width="%.2f" height="%.2f" rx="8" fill="url(#%s)" stroke="%s" stroke-width="1.3"/>`+"\n",
		float64(w)-1.5, float64(ctaH)-1.5, gradID, strokeCol)
	// Ghostline ring icon
	fmt.Fprintf(&b, `  <circle cx="%.1f" cy="%.1f" r="6" fill="none" stroke="%s" stroke-width="1.6"/>`+"\n", iconCX, iconCY, p.ctaInk)
	fmt.Fprintf(&b, `  <circle cx="%.1f" cy="%.1f" r="2.1" fill="%s"/>`+"\n", iconCX, iconCY, p.ctaInk)
	fmt.Fprintf(&b, `  <text x="%.1f" y="23.5" fill="%s" font-family="%s" font-size="%.1f" font-weight="600">%s</text>`+"\n",
		textX, p.ctaInk, fontFamily, fontSize, html.EscapeString(entry.CTAText))
	// External arrow glyph
	fmt.Fprintf(&b, `  <path d="M%.1f 15.5h5.5v5.5M%.1f 21l5.5-5.5" fill="none" stroke="%s" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>`+"\n",
		arrowX-1, arrowX-1, p.ctaInk)
	b.WriteString("</svg>\n")
	return b.String()
}

func updateReadmes(root string) error {
	type edit struct {
		path string
		body string
	}
	var edits []edit
	for _, r := range readmes {
		p := filepath.Join(root, filepath.FromSlash(r.File))
		rawBytes, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("read %s: %w", r.File, err)
		}
		raw := string(rawBytes)
		eol := "\n"
		if strings.Contains(raw, "\r\n") {
			eol = "\r\n"
		}
		start := strings.Index(raw, markStart)
		end := strings.Index(raw, markEnd)
		if start < 0 || end < start {
			return fmt.Errorf("%s missing markers %q / %q", r.File, markStart, markEnd)
		}
		block := strings.ReplaceAll(readmeBlock(r.Lang), "\n", eol)
		next := raw[:start] + block + raw[end+len(markEnd):]
		edits = append(edits, edit{path: p, body: next})
	}
	for _, e := range edits {
		if err := os.WriteFile(e.path, []byte(e.body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func generateSVGs(root string) error {
	langDir := filepath.Join(root, "docs", "images", "languages")
	ctaDir := filepath.Join(root, "docs", "images", "website")
	if err := os.MkdirAll(langDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(ctaDir, 0o755); err != nil {
		return err
	}
	for _, r := range readmes {
		for _, theme := range []string{"light", "dark"} {
			for _, active := range []bool{true, false} {
				state := "inactive"
				if active {
					state = "active"
				}
				p := filepath.Join(root, filepath.FromSlash(badgeRelPath(r.Lang, state, theme)))
				if err := os.WriteFile(p, []byte(renderLangBadge(r, active, theme)), 0o644); err != nil {
					return err
				}
			}
			cp := filepath.Join(root, filepath.FromSlash(ctaRelPath(r.Lang, theme)))
			if err := os.WriteFile(cp, []byte(renderCTAButton(r, theme)), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

func main() {
	root := flag.String("root", ".", "repository root")
	badgesOnly := flag.Bool("badges-only", false, "generate SVG badges without updating README marker blocks")
	flag.Parse()

	if err := generateSVGs(*root); err != nil {
		log.Fatal(err)
	}
	if !*badgesOnly {
		if err := updateReadmes(*root); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("genlangbar: wrote %d language SVGs and %d CTA SVGs\n", len(readmes)*4, len(readmes)*2)
}
