package model

import "time"

// ConvertOptions defines runtime options for a conversion job.
type ConvertOptions struct {
	URL           string
	OutputPath    string
	Timeout       time.Duration
	IncludeHeader bool
}

// Node is a normalized Trojan node parsed from subscription content.
type Node struct {
	Name           string
	Server         string
	Port           int
	Password       string
	SNI            string
	SkipCertVerify bool
}

// Warning records skipped entries during conversion.
type Warning struct {
	Line   int
	Raw    string
	Reason string
}

// ConvertResult summarizes a conversion run.
type ConvertResult struct {
	Total      int
	Valid      int
	Skipped    int
	OutputPath string
}
