package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"clash2surge/internal/model"
)

type fetcherStub struct {
	body []byte
	err  error
}

func (s fetcherStub) Fetch(_ context.Context, _ string) ([]byte, error) {
	return s.body, s.err
}

type decoderStub struct {
	lines []string
	err   error
}

func (s decoderStub) Decode(_ []byte) ([]string, error) {
	return s.lines, s.err
}

type parserStub struct {
	nodes map[string]model.Node
	errs  map[string]error
}

func (s parserStub) Parse(line string, _ int) (model.Node, error) {
	if err, ok := s.errs[line]; ok {
		return model.Node{}, err
	}
	node, ok := s.nodes[line]
	if !ok {
		return model.Node{}, errors.New("unknown line")
	}
	return node, nil
}

type rendererStub struct {
	output string
	err    error
}

func (s rendererStub) Render(_ []model.Node, _ model.ConvertResult, _ bool, _ string) (string, error) {
	return s.output, s.err
}

func TestConverterConvertPartialInvalidStillSucceeds(t *testing.T) {
	t.Parallel()

	temp := t.TempDir()
	stderr := &strings.Builder{}

	converter := Converter{
		Fetcher:  fetcherStub{body: []byte("dummy")},
		Decoder:  decoderStub{lines: []string{"good-1", "bad-1", "good-2"}},
		Parser:   parserStub{nodes: map[string]model.Node{"good-1": {Name: "A", Server: "a.com", Port: 443, Password: "p"}, "good-2": {Name: "A", Server: "b.com", Port: 443, Password: "p2"}}, errs: map[string]error{"bad-1": errors.New("bad line")}},
		Renderer: rendererStub{output: "A = trojan, a.com, 443, password=p, skip-cert-verify=false\nA-2 = trojan, b.com, 443, password=p2, skip-cert-verify=false\n"},
		ErrOut:   stderr,
	}

	result, err := converter.Convert(context.Background(), model.ConvertOptions{
		URL:           "https://example.com/rss/token?abc=1",
		OutputPath:    temp + "/out.list",
		Timeout:       15 * time.Second,
		IncludeHeader: true,
	})
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}

	if result.Total != 3 || result.Valid != 2 || result.Skipped != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if !strings.Contains(stderr.String(), "skip line 2") {
		t.Fatalf("expected warning in stderr, got %q", stderr.String())
	}
}

func TestConverterConvertAllInvalidFails(t *testing.T) {
	t.Parallel()

	stderr := &strings.Builder{}
	converter := Converter{
		Fetcher:  fetcherStub{body: []byte("dummy")},
		Decoder:  decoderStub{lines: []string{"bad-1"}},
		Parser:   parserStub{errs: map[string]error{"bad-1": errors.New("bad line")}},
		Renderer: rendererStub{},
		ErrOut:   stderr,
	}

	_, err := converter.Convert(context.Background(), model.ConvertOptions{
		URL:           "https://example.com/rss/token",
		OutputPath:    t.TempDir() + "/out.list",
		Timeout:       15 * time.Second,
		IncludeHeader: true,
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "no valid nodes") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestConverterConvertWriteFileFailure(t *testing.T) {
	t.Parallel()

	baseDir := t.TempDir()
	converter := Converter{
		Fetcher:  fetcherStub{body: []byte("dummy")},
		Decoder:  decoderStub{lines: []string{"good-1"}},
		Parser:   parserStub{nodes: map[string]model.Node{"good-1": {Name: "A", Server: "a.com", Port: 443, Password: "p"}}},
		Renderer: rendererStub{output: "A = trojan, a.com, 443, password=p, skip-cert-verify=false\n"},
	}

	_, err := converter.Convert(context.Background(), model.ConvertOptions{
		URL:           "https://example.com/rss/token",
		OutputPath:    baseDir + "/missing/out.list",
		Timeout:       15 * time.Second,
		IncludeHeader: false,
	})
	if err == nil {
		t.Fatalf("expected write error, got nil")
	}
	if !strings.Contains(err.Error(), "write output") {
		t.Fatalf("unexpected error: %v", err)
	}
}
