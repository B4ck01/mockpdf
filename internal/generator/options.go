package generator

import (
	"errors"
	"strings"

	"github.com/B4ck01/mockpdf/internal/layout"
)

const (
	DefaultLayout        = "report"
	DefaultPaper         = "A4"
	DefaultMinParagraphs = 2
	DefaultMaxParagraphs = 6
)

type Options struct {
	Pages         int
	Output        string
	Seed          int64
	SeedSet       bool
	Title         string
	Layout        string
	Paper         string
	MinParagraphs int
	MaxParagraphs int
	Header        bool
	Footer        bool
	PageNumbers   bool
	Overwrite     bool
}

func (o Options) Normalized() Options {
	normalized := o
	normalized.Output = strings.TrimSpace(normalized.Output)
	normalized.Title = strings.TrimSpace(normalized.Title)
	normalized.Layout = strings.ToLower(strings.TrimSpace(normalized.Layout))
	normalized.Paper = strings.TrimSpace(normalized.Paper)

	if normalized.Layout == "" {
		normalized.Layout = DefaultLayout
	}

	switch {
	case normalized.Paper == "":
		normalized.Paper = DefaultPaper
	case strings.EqualFold(normalized.Paper, "a4"):
		normalized.Paper = "A4"
	case strings.EqualFold(normalized.Paper, "letter"):
		normalized.Paper = "Letter"
	}

	return normalized
}

func (o Options) Validate() error {
	normalized := o.Normalized()

	switch {
	case normalized.Pages < 1:
		return errors.New("--pages must be greater than zero")
	case normalized.Output == "":
		return errors.New("--output is required")
	case normalized.MinParagraphs < 1:
		return errors.New("--min-paragraphs must be greater than zero")
	case normalized.MaxParagraphs < 1:
		return errors.New("--max-paragraphs must be greater than zero")
	case normalized.MinParagraphs > normalized.MaxParagraphs:
		return errors.New("--min-paragraphs cannot be greater than --max-paragraphs")
	}

	if _, err := layout.ResolvePreset(normalized.Layout); err != nil {
		return err
	}

	if _, err := layout.ResolvePaper(normalized.Paper); err != nil {
		return err
	}

	return nil
}
