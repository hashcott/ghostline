// Package spoofdpi is the SpoofDPI v1.8.2 engine for macOS selective TUN mode.
// It builds argv for preset and custom strategies and validates user-supplied
// flags against a strict --desync-* allowlist.
package spoofdpi

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hashcott/ghostline/internal/dpi"
)

const defaultSafeSNI = "www.google.com"

type engine struct{}

// New returns the SpoofDPI engine.
func New() dpi.Engine { return engine{} }

func (engine) ID() string                    { return "spoofdpi" }
func (engine) Exe() string                   { return "spoofdpi" }
func (engine) HotReloadsLists() bool         { return true }
func (engine) Files() map[string]string      { return currentPins() }
func (engine) ValidateCustom(s string) error { _, err := validateCustom(s); return err }

func (engine) Strategies() []dpi.Strategy {
	return []dpi.Strategy{
		{ID: "s-split", Name: map[string]string{
			"vi": "Nhẹ", "en": "Light", "zh": "轻度", "zh-TW": "輕度",
			"es": "Suave", "de": "Leicht", "ja": "軽度", "ko": "약함",
			"fr": "Léger", "ru": "Лёгкий", "tr": "Hafif", "pt-BR": "Leve",
			"uk": "Легкий", "ar": "خفيف",
		}},
		{ID: "s-disorder", Name: map[string]string{
			"vi": "Vừa", "en": "Medium", "zh": "中度", "zh-TW": "中度",
			"es": "Medio", "de": "Mittel", "ja": "中度", "ko": "보통",
			"fr": "Moyen", "ru": "Средний", "tr": "Orta", "pt-BR": "Médio",
			"uk": "Середній", "ar": "متوسط",
		}},
		{ID: "s-fake", Name: map[string]string{
			"vi": "Mạnh", "en": "Strong", "zh": "强力", "zh-TW": "強力",
			"es": "Fuerte", "de": "Stark", "ja": "強力", "ko": "강함",
			"fr": "Fort", "ru": "Сильный", "tr": "Güçlü", "pt-BR": "Forte",
			"uk": "Сильний", "ar": "قوي",
		}},
		{ID: "s-fake-disorder", Name: map[string]string{
			"vi": "Rất mạnh", "en": "Extreme", "zh": "极强", "zh-TW": "極強",
			"es": "Extremo", "de": "Extrem", "ja": "最強", "ko": "최대",
			"fr": "Extrême", "ru": "Максимальный", "tr": "Aşırı", "pt-BR": "Extremo",
			"uk": "Максимальний", "ar": "أقصى",
		}},
	}
}

var baseArgs = []string{
	"serve",
	"--clean",
	"--app-mode", "tun",
	"--no-tui",
	"--ipv6=false",
}

var presets = map[string][]string{
	"s-split": {
		"--desync-tls-split-mode", "sni",
		"--desync-quic-mode", "drop",
	},
	"s-disorder": {
		"--desync-tls-split-mode", "chunk:3",
		"--desync-tls-disorder",
		"--desync-quic-mode", "drop",
	},
	"s-fake": {
		"--desync-tls-split-mode", "sni",
		"--desync-tls-fake-preflight", "2",
		"--desync-tls-syn-ack-timeout", "300",
		"--desync-quic-mode", "fake",
		"--desync-quic-fake-preflight", "2",
	},
	"s-fake-disorder": {
		"--desync-tls-split-mode", "chunk:3",
		"--desync-tls-disorder",
		"--desync-tls-fake-preflight", "2",
		"--desync-tls-syn-ack-timeout", "300",
		"--desync-quic-mode", "drop",
	},
}

// Args builds the argv for a SpoofDPI preset or validated custom strategy.
func (engine) Args(p dpi.Plan) ([]string, error) {
	if p.Strategy == "custom" {
		custom, err := validateCustom(p.Custom)
		if err != nil {
			return nil, err
		}
		args := slices.Clone(baseArgs)
		if !hasSafeSNI(custom) {
			args = append(args, "--desync-safe-sni", defaultSafeSNI)
		}
		return append(args, custom...), nil
	}

	tail, ok := presets[p.Strategy]
	if !ok {
		return nil, fmt.Errorf("spoofdpi: unknown strategy %q", p.Strategy)
	}
	args := slices.Clone(baseArgs)
	args = append(args, "--desync-safe-sni", defaultSafeSNI)
	return append(args, tail...), nil
}

func hasSafeSNI(args []string) bool {
	for _, a := range args {
		if a == "--desync-safe-sni" || strings.HasPrefix(a, "--desync-safe-sni=") {
			return true
		}
	}
	return false
}
