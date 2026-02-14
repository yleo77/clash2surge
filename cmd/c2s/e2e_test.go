package main

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunE2E(t *testing.T) {
	t.Parallel()

	subscriptionBody := strings.Join([]string{
		"trojan://secret@hk.example.com:443?sni=cdn.hk.example.com#HK",
		"trojan://secret2@jp.example.com:443#JP",
	}, "\n")
	encoded := base64.StdEncoding.EncodeToString([]byte(subscriptionBody))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, encoded)
	}))
	defer server.Close()

	outputPath := filepath.Join(t.TempDir(), "surge.list")
	stderr := &strings.Builder{}

	exitCode := run([]string{"-u", server.URL, "-o", outputPath}, stderr)
	if exitCode != 0 {
		t.Fatalf("run() exit = %d, stderr = %s", exitCode, stderr.String())
	}

	content, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}

	text := string(content)
	if !strings.Contains(text, "HK = trojan, hk.example.com, 443, password=secret, sni=cdn.hk.example.com, skip-cert-verify=false") {
		t.Fatalf("unexpected HK line: %s", text)
	}
	if !strings.Contains(text, "JP = trojan, jp.example.com, 443, password=secret2, skip-cert-verify=false") {
		t.Fatalf("unexpected JP line: %s", text)
	}
	if !strings.Contains(stderr.String(), "converted total=2 valid=2 skipped=0") {
		t.Fatalf("stderr summary missing: %s", stderr.String())
	}
}
