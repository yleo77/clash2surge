package subscription

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestAutoDecoderDecode(t *testing.T) {
	t.Parallel()

	plain := strings.Join([]string{
		"trojan://pass1@example.com:443#node-1",
		"",
		"  trojan://pass2@example.com:8443#node-2  ",
	}, "\n")

	std := base64.StdEncoding.EncodeToString([]byte(plain))
	urlRaw := base64.RawURLEncoding.EncodeToString([]byte(plain))
	rawStd := base64.RawStdEncoding.EncodeToString([]byte(plain))

	tests := []struct {
		name    string
		input   []byte
		wantLen int
		wantErr bool
	}{
		{name: "plain text", input: []byte(plain), wantLen: 2},
		{name: "std base64", input: []byte(std), wantLen: 2},
		{name: "url safe raw base64", input: []byte(urlRaw), wantLen: 2},
		{name: "raw std base64", input: []byte(rawStd), wantLen: 2},
		{name: "invalid base64", input: []byte("@@@not-base64@@@"), wantErr: true},
		{name: "decoded no trojan", input: []byte(base64.StdEncoding.EncodeToString([]byte("hello"))), wantErr: true},
	}

	decoder := AutoDecoder{}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := decoder.Decode(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			if len(got) != tc.wantLen {
				t.Fatalf("Decode() len = %d, want %d", len(got), tc.wantLen)
			}
		})
	}
}
