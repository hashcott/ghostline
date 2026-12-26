package spoofdpi

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/hashcott/ghostline/internal/dpi"
)

type intRange struct {
	min int
	max int
}

var (
	boolFlags = map[string]bool{
		"--desync-tls-disorder":        true,
		"--desync-tls-skip":            true,
		"--desync-tls-fake-bad-md5sig": true,
		"--desync-quic-skip":           true,
		"--desync-udp-skip":            true,
	}

	intFlags = map[string]intRange{
		"--desync-tls-fake-preflight":  {0, 20},
		"--desync-tls-fake-stutter":    {0, 10},
		"--desync-tls-syn-ack-timeout": {0, 65535},
		"--desync-fake-ttl-default":    {1, 255},
		"--desync-fake-ttl-min":        {1, 255},
		"--desync-fake-ttl-max":        {1, 255},
		"--desync-fake-ttl-offset":     {-255, 255},
		"--desync-quic-fake-preflight": {0, 20},
		"--desync-udp-fake-preflight":  {0, 20},
	}

	offsetFlags = map[string]bool{
		"--desync-tls-fake-seq-offset": true,
		"--desync-tls-fake-ack-offset": true,
	}

	hexArrayFlags = map[string]bool{
		"--desync-tls-fake-preflight-data": true,
		"--desync-udp-fake-preflight-data": true,
	}

	splitModes = map[string]bool{
		"sni":        true,
		"random":     true,
		"chunk":      true,
		"first-byte": true,
		"none":       true,
	}

	quicModes = map[string]bool{
		"fake": true,
		"drop": true,
	}

	reDigits   = regexp.MustCompile(`^[0-9]+$`)
	reHexByte  = regexp.MustCompile(`^(0[xX])?[0-9a-fA-F]{1,2}$`)
	reHostname = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)
)

const (
	maxChunkSize     = 65535
	maxHexArrayBytes = 1500
)

func validateCustom(s string) ([]string, error) {
	toks, err := dpi.Tokenize(s)
	if err != nil {
		return nil, err
	}
	if len(toks) == 0 {
		return nil, errors.New("spoofdpi: custom args are empty")
	}

	out := make([]string, 0, len(toks))
	for i := 0; i < len(toks); i++ {
		tok := toks[i]
		if !strings.HasPrefix(tok, "--") {
			return nil, fmt.Errorf("%w: %q", dpi.ErrForbiddenFlag, tok)
		}
		flag, eqVal, hasEq := strings.Cut(tok, "=")

		if boolFlags[flag] {
			if hasEq {
				if eqVal != "true" && eqVal != "false" {
					return nil, fmt.Errorf("spoofdpi: %s expects true or false", flag)
				}
				out = append(out, flag+"="+eqVal)
			} else {
				out = append(out, flag)
			}
			continue
		}

		// Determine if flag is a known value-taking flag before consuming next token.
		_, isInt := intFlags[flag]
		knownValue := isInt || offsetFlags[flag] || hexArrayFlags[flag] ||
			flag == "--desync-tls-split-mode" || flag == "--desync-quic-mode" || flag == "--desync-safe-sni"
		if !knownValue {
			return nil, fmt.Errorf("%w: %q", dpi.ErrForbiddenFlag, flag)
		}

		val := eqVal
		if !hasEq {
			if i+1 >= len(toks) {
				return nil, fmt.Errorf("spoofdpi: %s requires a value", flag)
			}
			i++
			val = toks[i]
		}

		norm, err := validateFlagValue(flag, val)
		if err != nil {
			return nil, err
		}
		if hasEq || strings.HasPrefix(norm, "-") {
			out = append(out, flag+"="+norm)
		} else {
			out = append(out, flag, norm)
		}
	}
	return out, nil
}

func validateFlagValue(flag, val string) (string, error) {
	if r, ok := intFlags[flag]; ok {
		n, err := strconv.Atoi(val)
		if err != nil || n < r.min || n > r.max {
			return "", fmt.Errorf("spoofdpi: %s must be an integer between %d and %d", flag, r.min, r.max)
		}
		return val, nil
	}
	if offsetFlags[flag] {
		if _, err := strconv.ParseInt(val, 10, 32); err != nil {
			return "", fmt.Errorf("spoofdpi: %s must be a 32-bit integer", flag)
		}
		return val, nil
	}
	if hexArrayFlags[flag] {
		if !validHexBytes(val) {
			return "", fmt.Errorf("spoofdpi: %s must be comma-separated hex bytes", flag)
		}
		return val, nil
	}
	switch flag {
	case "--desync-tls-split-mode":
		if !validSplitMode(val) {
			return "", fmt.Errorf("spoofdpi: invalid %s %q", flag, val)
		}
		return val, nil
	case "--desync-quic-mode":
		if !quicModes[val] {
			return "", fmt.Errorf("spoofdpi: %s must be fake or drop", flag)
		}
		return val, nil
	case "--desync-safe-sni":
		lower := strings.ToLower(val)
		if len(lower) > 253 || !reHostname.MatchString(lower) {
			return "", fmt.Errorf("spoofdpi: %s must be a valid hostname", flag)
		}
		return lower, nil
	}
	return "", fmt.Errorf("%w: %q", dpi.ErrForbiddenFlag, flag)
}

func validSplitMode(v string) bool {
	if splitModes[v] {
		return true
	}
	sizeStr, ok := strings.CutPrefix(v, "chunk:")
	if !ok || !reDigits.MatchString(sizeStr) {
		return false
	}
	n, err := strconv.Atoi(sizeStr)
	return err == nil && n >= 1 && n <= maxChunkSize
}

func validHexBytes(v string) bool {
	if v == "" {
		return false
	}
	parts := strings.Split(v, ",")
	if len(parts) > maxHexArrayBytes {
		return false
	}
	for _, p := range parts {
		if !reHexByte.MatchString(p) {
			return false
		}
	}
	return true
}
