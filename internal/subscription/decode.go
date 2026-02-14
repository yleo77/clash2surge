package subscription

import (
	"encoding/base64"
	"fmt"
	"strings"
)

// AutoDecoder accepts either plain trojan list text or base64 encoded content.
type AutoDecoder struct{}

func (AutoDecoder) Decode(input []byte) ([]string, error) {
	trimmed := strings.TrimSpace(string(input))
	if trimmed == "" {
		return nil, fmt.Errorf("empty subscription body")
	}

	if strings.Contains(trimmed, "trojan://") {
		lines := splitLines(trimmed)
		if !hasTrojanLine(lines) {
			return nil, fmt.Errorf("subscription does not contain trojan nodes")
		}
		return lines, nil
	}

	decoders := []struct {
		name string
		enc  *base64.Encoding
	}{
		{name: "RawStd", enc: base64.RawStdEncoding},
		{name: "Std", enc: base64.StdEncoding},
		{name: "RawURL", enc: base64.RawURLEncoding},
		{name: "URL", enc: base64.URLEncoding},
	}

	var attempts []string
	for _, d := range decoders {
		decoded, err := d.enc.DecodeString(trimmed)
		if err != nil {
			attempts = append(attempts, fmt.Sprintf("%s:%v", d.name, err))
			continue
		}

		lines := splitLines(string(decoded))
		if !hasTrojanLine(lines) {
			attempts = append(attempts, fmt.Sprintf("%s:decoded body has no trojan line", d.name))
			continue
		}
		return lines, nil
	}

	return nil, fmt.Errorf("decode subscription failed (%s)", strings.Join(attempts, "; "))
}

func splitLines(s string) []string {
	normalized := strings.ReplaceAll(s, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")
	lines := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

func hasTrojanLine(lines []string) bool {
	for _, line := range lines {
		if strings.HasPrefix(line, "trojan://") {
			return true
		}
	}
	return false
}
