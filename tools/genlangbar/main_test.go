package main

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderBadgesAndCTA_ValidXML(t *testing.T) {
	if len(readmes) != 14 {
		t.Fatalf("expected 14 READMEs, got %d", len(readmes))
	}
	for _, r := range readmes {
		for _, theme := range []string{"light", "dark"} {
			for _, active := range []bool{true, false} {
				svg := renderLangBadge(r, active, theme)
				if err := xml.Unmarshal([]byte(svg), new(any)); err != nil {
					t.Fatalf("invalid SVG for %s active=%v theme=%s: %v", r.Lang, active, theme, err)
				}
				if !strings.Contains(svg, r.Name) {
					t.Fatalf("missing label %q in %s badge", r.Name, r.Lang)
				}
			}
			cta := renderCTAButton(r, theme)
			if err := xml.Unmarshal([]byte(cta), new(any)); err != nil {
				t.Fatalf("invalid CTA SVG for %s theme=%s: %v", r.Lang, theme, err)
			}
		}
	}
}

func TestReadmeHref_RelativePaths(t *testing.T) {
	cases := []struct {
		from, to, want string
	}{
		{"README.md", "README.md", "#ghostline"},
		{"README.md", "README.vi.md", "README.vi.md"},
		{"README.md", "readme/README.ja.md", "readme/README.ja.md"},
		{"README.vi.md", "README.md", "README.md"},
		{"readme/README.ja.md", "README.md", "../README.md"},
		{"readme/README.ja.md", "README.vi.md", "../README.vi.md"},
		{"readme/README.ja.md", "readme/README.ko.md", "README.ko.md"},
		{"readme/README.ja.md", "readme/README.ja.md", "#ghostline"},
	}
	for _, tc := range cases {
		if got := readmeHref(tc.from, tc.to); got != tc.want {
			t.Errorf("readmeHref(%q, %q) = %q, want %q", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestGenerateAndUpdateReadmes(t *testing.T) {
	dir := t.TempDir()
	for _, r := range readmes {
		p := filepath.Join(dir, filepath.FromSlash(r.File))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		seed := "# Ghostline\n\n" + markStart + "\nplaceholder\n" + markEnd + "\n"
		if err := os.WriteFile(p, []byte(seed), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := generateSVGs(dir); err != nil {
		t.Fatal(err)
	}
	if err := updateReadmes(dir); err != nil {
		t.Fatal(err)
	}
	jaBytes, err := os.ReadFile(filepath.Join(dir, "readme", "README.ja.md"))
	if err != nil {
		t.Fatal(err)
	}
	ja := string(jaBytes)
	if !strings.Contains(ja, `srcset="../docs/images/languages/ja-active-dark.svg"`) {
		t.Fatalf("expected active dark badge in README.ja.md, got:\n%s", ja)
	}
	if !strings.Contains(ja, `href="../README.md"`) {
		t.Fatalf("expected relative link to ../README.md in README.ja.md")
	}
}
