package surge

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"clash2surge/internal/model"
)

// TextRenderer renders normalized nodes into Surge list text.
type TextRenderer struct {
	Now func() time.Time
}

func (r TextRenderer) Render(nodes []model.Node, meta model.ConvertResult, includeHeader bool, source string) (string, error) {
	if len(nodes) == 0 {
		return "", fmt.Errorf("no nodes to render")
	}

	nodes = EnsureUniqueNames(nodes)

	generatedAt := time.Now().UTC()
	if r.Now != nil {
		generatedAt = r.Now().UTC()
	}

	var builder strings.Builder
	if includeHeader {
		builder.WriteString("# generated-by: clash2surge\n")
		builder.WriteString(fmt.Sprintf("# generated-at: %s\n", generatedAt.Format(time.RFC3339)))
		builder.WriteString(fmt.Sprintf("# source: %s\n", sanitizeSource(source)))
		builder.WriteString(fmt.Sprintf("# total: %d valid: %d skipped: %d\n\n", meta.Total, meta.Valid, meta.Skipped))
	}

	for _, node := range nodes {
		parts := []string{
			fmt.Sprintf("%s = trojan", node.Name),
			node.Server,
			fmt.Sprintf("%d", node.Port),
			fmt.Sprintf("password=%s", node.Password),
		}
		if node.SNI != "" {
			parts = append(parts, fmt.Sprintf("sni=%s", node.SNI))
		}
		parts = append(parts, fmt.Sprintf("skip-cert-verify=%t", node.SkipCertVerify))
		builder.WriteString(strings.Join(parts, ", "))
		builder.WriteString("\n")
	}

	return builder.String(), nil
}

func sanitizeSource(source string) string {
	parsed, err := url.Parse(strings.TrimSpace(source))
	if err != nil {
		return source
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String()
}
