package surge

import (
	"strings"
	"testing"
	"time"

	"clash2surge/internal/model"
)

func TestEnsureUniqueNames(t *testing.T) {
	t.Parallel()

	nodes := []model.Node{
		{Name: "HK", Server: "a.com", Port: 443, Password: "p1"},
		{Name: "HK", Server: "b.com", Port: 443, Password: "p2"},
		{Name: "HK", Server: "c.com", Port: 443, Password: "p3"},
		{Name: "JP", Server: "d.com", Port: 443, Password: "p4"},
	}

	got := EnsureUniqueNames(nodes)
	if got[0].Name != "HK" || got[1].Name != "HK-2" || got[2].Name != "HK-3" || got[3].Name != "JP" {
		t.Fatalf("dedupe result unexpected: %#v", got)
	}
}

func TestTextRendererRender(t *testing.T) {
	t.Parallel()

	renderer := TextRenderer{
		Now: func() time.Time {
			return time.Date(2026, 2, 14, 20, 0, 0, 0, time.UTC)
		},
	}

	nodes := []model.Node{
		{Name: "香港", Server: "hk.example.com", Port: 443, Password: "pass", SNI: "cdn.hk.example.com", SkipCertVerify: true},
		{Name: "日本", Server: "jp.example.com", Port: 443, Password: "pass2", SkipCertVerify: false},
	}
	meta := model.ConvertResult{Total: 3, Valid: 2, Skipped: 1, OutputPath: "/tmp/out.list"}

	output, err := renderer.Render(nodes, meta, true, "https://example.com/rss/token?secret=abc")
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	if !strings.Contains(output, "# generated-at: 2026-02-14T20:00:00Z") {
		t.Fatalf("header missing generated-at: %s", output)
	}
	if strings.Contains(output, "secret=abc") {
		t.Fatalf("source query should be stripped: %s", output)
	}
	if !strings.Contains(output, "香港 = trojan, hk.example.com, 443, password=pass, sni=cdn.hk.example.com, skip-cert-verify=true") {
		t.Fatalf("first node line unexpected: %s", output)
	}
	if !strings.Contains(output, "日本 = trojan, jp.example.com, 443, password=pass2, skip-cert-verify=false") {
		t.Fatalf("second node line unexpected: %s", output)
	}
}

func TestTextRendererRenderNoHeader(t *testing.T) {
	t.Parallel()

	renderer := TextRenderer{}
	meta := model.ConvertResult{}
	output, err := renderer.Render([]model.Node{{Name: "N", Server: "a.com", Port: 443, Password: "p"}}, meta, false, "https://example.com/x")
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if strings.HasPrefix(output, "#") {
		t.Fatalf("expected no header, got: %s", output)
	}
}
