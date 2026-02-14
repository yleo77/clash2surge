package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"clash2surge/internal/app"
	"clash2surge/internal/fetch"
	"clash2surge/internal/model"
	"clash2surge/internal/subscription"
	"clash2surge/internal/surge"
	"clash2surge/internal/trojan"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, errOut io.Writer) int {
	fs := flag.NewFlagSet("c2s", flag.ContinueOnError)
	fs.SetOutput(errOut)

	var subscriptionURL string
	var outputPath string
	timeout := 15 * time.Second
	noHeader := false

	fs.StringVar(&subscriptionURL, "u", "", "Shadowrocket subscription URL")
	fs.StringVar(&subscriptionURL, "url", "", "Shadowrocket subscription URL")
	fs.StringVar(&outputPath, "o", "", "Output file path")
	fs.StringVar(&outputPath, "output", "", "Output file path")
	fs.DurationVar(&timeout, "t", 15*time.Second, "Request timeout")
	fs.DurationVar(&timeout, "timeout", 15*time.Second, "Request timeout")
	fs.BoolVar(&noHeader, "no-header", false, "Disable output header comments")

	fs.Usage = func() {
		fmt.Fprintln(errOut, "Usage: c2s -u <url> -o <file> [-t 15s] [--no-header]")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}

	subscriptionURL = strings.TrimSpace(subscriptionURL)
	outputPath = strings.TrimSpace(outputPath)

	if subscriptionURL == "" || outputPath == "" {
		fs.Usage()
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	converter := app.Converter{
		Fetcher:  fetch.NewHTTPFetcher(timeout),
		Decoder:  subscription.AutoDecoder{},
		Parser:   trojan.URIParser{},
		Renderer: surge.TextRenderer{},
		ErrOut:   errOut,
	}

	_, err := converter.Convert(ctx, model.ConvertOptions{
		URL:           subscriptionURL,
		OutputPath:    outputPath,
		Timeout:       timeout,
		IncludeHeader: !noHeader,
	})
	if err != nil {
		fmt.Fprintf(errOut, "error: %v\n", err)
		return 1
	}

	return 0
}
