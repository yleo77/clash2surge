package trojan

import (
	"strings"
	"testing"
)

func TestURIParserParse(t *testing.T) {
	t.Parallel()

	parser := URIParser{}

	tests := []struct {
		name       string
		line       string
		wantName   string
		wantServer string
		wantPort   int
		wantPass   string
		wantSNI    string
		wantSkip   bool
		wantErr    string
	}{
		{
			name:       "valid trojan",
			line:       "trojan://secret@example.com:443?sni=cdn.example.com&allowInsecure=1#%E9%A6%99%E6%B8%AF",
			wantName:   "香港",
			wantServer: "example.com",
			wantPort:   443,
			wantPass:   "secret",
			wantSNI:    "cdn.example.com",
			wantSkip:   true,
		},
		{
			name:       "fallback host port name",
			line:       "trojan://secret@example.com:8443",
			wantName:   "example.com:8443",
			wantServer: "example.com",
			wantPort:   8443,
			wantPass:   "secret",
		},
		{
			name:       "peer fallback to sni",
			line:       "trojan://secret@example.com:443?peer=peer.example.com",
			wantName:   "example.com:443",
			wantServer: "example.com",
			wantPort:   443,
			wantPass:   "secret",
			wantSNI:    "peer.example.com",
		},
		{
			name:    "missing password",
			line:    "trojan://@example.com:443#n",
			wantErr: "missing password",
		},
		{
			name:    "missing port",
			line:    "trojan://secret@example.com#n",
			wantErr: "missing port",
		},
		{
			name:    "wrong scheme",
			line:    "vmess://secret@example.com:443#n",
			wantErr: "unsupported scheme",
		},
		{
			name:    "unsupported transport type",
			line:    "trojan://secret@example.com:443?type=ws#n",
			wantErr: "unsupported transport type",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			node, err := parser.Parse(tc.line, 1)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if node.Name != tc.wantName {
				t.Fatalf("Name = %q, want %q", node.Name, tc.wantName)
			}
			if node.Server != tc.wantServer {
				t.Fatalf("Server = %q, want %q", node.Server, tc.wantServer)
			}
			if node.Port != tc.wantPort {
				t.Fatalf("Port = %d, want %d", node.Port, tc.wantPort)
			}
			if node.Password != tc.wantPass {
				t.Fatalf("Password = %q, want %q", node.Password, tc.wantPass)
			}
			if node.SNI != tc.wantSNI {
				t.Fatalf("SNI = %q, want %q", node.SNI, tc.wantSNI)
			}
			if node.SkipCertVerify != tc.wantSkip {
				t.Fatalf("SkipCertVerify = %v, want %v", node.SkipCertVerify, tc.wantSkip)
			}
		})
	}
}
