package cli

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/B4ck01/mockpdf/internal/generator"
)

func (a *App) runGenerate(args []string) int {
	normalizedArgs := normalizeGenerateArgs(args)

	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var opts generator.Options
	var help bool

	fs.IntVar(&opts.Pages, "pages", 0, "Number of pages to generate")
	fs.IntVar(&opts.Pages, "p", 0, "Number of pages to generate")
	fs.StringVar(&opts.Output, "output", "", "Output PDF path")
	fs.StringVar(&opts.Output, "o", "", "Output PDF path")
	fs.Int64Var(&opts.Seed, "seed", 0, "Seed for deterministic generation")
	fs.Int64Var(&opts.Seed, "s", 0, "Seed for deterministic generation")
	fs.StringVar(&opts.Title, "title", "", "Document title")
	fs.StringVar(&opts.Title, "t", "", "Document title")
	fs.StringVar(&opts.Layout, "layout", generator.DefaultLayout, "Layout preset")
	fs.StringVar(&opts.Layout, "l", generator.DefaultLayout, "Layout preset")
	fs.StringVar(&opts.Paper, "paper", generator.DefaultPaper, "Paper size")
	fs.StringVar(&opts.Paper, "P", generator.DefaultPaper, "Paper size")
	fs.IntVar(&opts.MinParagraphs, "min-paragraphs", generator.DefaultMinParagraphs, "Minimum paragraphs per page")
	fs.IntVar(&opts.MinParagraphs, "m", generator.DefaultMinParagraphs, "Minimum paragraphs per page")
	fs.IntVar(&opts.MaxParagraphs, "max-paragraphs", generator.DefaultMaxParagraphs, "Maximum paragraphs per page")
	fs.IntVar(&opts.MaxParagraphs, "M", generator.DefaultMaxParagraphs, "Maximum paragraphs per page")
	fs.BoolVar(&opts.Header, "header", false, "Enable page headers")
	fs.BoolVar(&opts.Header, "H", false, "Enable page headers")
	fs.BoolVar(&opts.Footer, "footer", false, "Enable page footers")
	fs.BoolVar(&opts.Footer, "F", false, "Enable page footers")
	fs.BoolVar(&opts.PageNumbers, "page-numbers", false, "Enable page numbers")
	fs.BoolVar(&opts.PageNumbers, "n", false, "Enable page numbers")
	fs.BoolVar(&opts.Overwrite, "overwrite", false, "Replace existing output file")
	fs.BoolVar(&opts.Overwrite, "w", false, "Replace existing output file")
	fs.BoolVar(&help, "help", false, "Show help for generate")
	fs.BoolVar(&help, "h", false, "Show help for generate")

	if err := fs.Parse(normalizedArgs); err != nil {
		fmt.Fprintln(a.stderr, err)
		fmt.Fprintln(a.stderr)
		writeGenerateHelp(a.stderr)
		return 1
	}

	if help {
		writeGenerateHelp(a.stdout)
		return 0
	}

	if fs.NArg() > 0 {
		fmt.Fprintln(a.stderr, "generate does not accept positional arguments")
		fmt.Fprintln(a.stderr)
		writeGenerateHelp(a.stderr)
		return 1
	}

	opts.SeedSet = hasExplicitSeed(normalizedArgs)
	opts = opts.Normalized()

	if err := opts.Validate(); err != nil {
		fmt.Fprintln(a.stderr, err)
		fmt.Fprintln(a.stderr)
		writeGenerateHelp(a.stderr)
		return 1
	}

	result, err := a.service.Generate(opts)
	if err != nil {
		fmt.Fprintf(a.stderr, "generate failed: %v\n", err)
		return 1
	}

	outputPath, err := filepath.Abs(result.OutputPath)
	if err != nil {
		outputPath = result.OutputPath
	}

	fmt.Fprintf(a.stdout, "Generated %d-page PDF at %s\n", result.Pages, outputPath)
	fmt.Fprintf(a.stdout, "Seed: %d\n", result.Seed)
	return 0
}

func normalizeGenerateArgs(args []string) []string {
	normalized := make([]string, len(args))
	for i, arg := range args {
		switch {
		case arg == "--headers":
			normalized[i] = "--header"
		case arg == "--footers":
			normalized[i] = "--footer"
		case arg == "--paragraphs-min":
			normalized[i] = "--min-paragraphs"
		case arg == "--paragraphs-max":
			normalized[i] = "--max-paragraphs"
		case strings.HasPrefix(arg, "--headers="):
			normalized[i] = "--header=" + strings.TrimPrefix(arg, "--headers=")
		case strings.HasPrefix(arg, "--footers="):
			normalized[i] = "--footer=" + strings.TrimPrefix(arg, "--footers=")
		case strings.HasPrefix(arg, "--paragraphs-min="):
			normalized[i] = "--min-paragraphs=" + strings.TrimPrefix(arg, "--paragraphs-min=")
		case strings.HasPrefix(arg, "--paragraphs-max="):
			normalized[i] = "--max-paragraphs=" + strings.TrimPrefix(arg, "--paragraphs-max=")
		default:
			normalized[i] = arg
		}
	}

	return normalized
}

func hasExplicitSeed(args []string) bool {
	for _, arg := range args {
		if arg == "--seed" || strings.HasPrefix(arg, "--seed=") || arg == "-seed" || strings.HasPrefix(arg, "-seed=") || arg == "-s" || strings.HasPrefix(arg, "-s=") {
			return true
		}
	}

	return false
}
