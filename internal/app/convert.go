package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"clash2surge/internal/model"
)

// Fetcher retrieves subscription content.
type Fetcher interface {
	Fetch(ctx context.Context, u string) ([]byte, error)
}

// Decoder decodes subscription body into raw lines.
type Decoder interface {
	Decode([]byte) ([]string, error)
}

// Parser parses one line into a normalized node.
type Parser interface {
	Parse(line string, lineNo int) (model.Node, error)
}

// Renderer renders nodes into Surge-compatible text.
type Renderer interface {
	Render(nodes []model.Node, meta model.ConvertResult, includeHeader bool, source string) (string, error)
}

// Converter orchestrates full conversion pipeline.
type Converter struct {
	Fetcher  Fetcher
	Decoder  Decoder
	Parser   Parser
	Renderer Renderer
	ErrOut   io.Writer
}

func (c Converter) Convert(ctx context.Context, opts model.ConvertOptions) (model.ConvertResult, error) {
	result := model.ConvertResult{OutputPath: opts.OutputPath}

	if strings.TrimSpace(opts.URL) == "" {
		return result, fmt.Errorf("url is required")
	}
	if strings.TrimSpace(opts.OutputPath) == "" {
		return result, fmt.Errorf("output path is required")
	}
	if c.Fetcher == nil || c.Decoder == nil || c.Parser == nil || c.Renderer == nil {
		return result, fmt.Errorf("converter dependencies are not fully configured")
	}

	body, err := c.Fetcher.Fetch(ctx, opts.URL)
	if err != nil {
		return result, err
	}

	lines, err := c.Decoder.Decode(body)
	if err != nil {
		return result, err
	}

	warnings := make([]model.Warning, 0)
	nodes := make([]model.Node, 0, len(lines))
	for i, line := range lines {
		node, parseErr := c.Parser.Parse(line, i+1)
		if parseErr != nil {
			warnings = append(warnings, model.Warning{
				Line:   i + 1,
				Raw:    line,
				Reason: parseErr.Error(),
			})
			continue
		}
		nodes = append(nodes, node)
	}

	result.Total = len(lines)
	result.Valid = len(nodes)
	result.Skipped = len(warnings)

	if c.ErrOut != nil {
		for _, w := range warnings {
			fmt.Fprintf(c.ErrOut, "skip line %d: %s\n", w.Line, w.Reason)
		}
	}

	if len(nodes) == 0 {
		if c.ErrOut != nil {
			fmt.Fprintf(c.ErrOut, "converted total=%d valid=%d skipped=%d output=%s\n", result.Total, result.Valid, result.Skipped, result.OutputPath)
		}
		return result, fmt.Errorf("no valid nodes")
	}

	content, err := c.Renderer.Render(nodes, result, opts.IncludeHeader, opts.URL)
	if err != nil {
		return result, err
	}

	if err := os.WriteFile(opts.OutputPath, []byte(content), 0o644); err != nil {
		return result, fmt.Errorf("write output: %w", err)
	}

	if c.ErrOut != nil {
		fmt.Fprintf(c.ErrOut, "converted total=%d valid=%d skipped=%d output=%s\n", result.Total, result.Valid, result.Skipped, result.OutputPath)
	}

	return result, nil
}
