package cli

import (
	"fmt"
	"io"
)

func writeRootHelp(w io.Writer) {
	fmt.Fprint(w, `MockPDF - Generate realistic synthetic PDFs for tests, demos, and benchmarks

Usage:
  mockpdf [command]

Available Commands:
  generate    Generate a synthetic PDF with lorem ipsum content
  version     Print the current version and build information
  help        Show help for a command

Flags:
  -h, --help  Show help for mockpdf

Generate Flags:
  -p, --pages int              Number of pages to generate (required)
  -o, --output string          Output PDF path (required)
  -s, --seed int               Seed for deterministic generation
  -t, --title string           Logical document title
  -l, --layout string          Layout preset: report | manual | book | invoice (default "report")
  -P, --paper string           Paper size: A4 | Letter (default "A4")
  -m, --min-paragraphs int     Minimum paragraphs per page (default 2)
  -M, --max-paragraphs int     Maximum paragraphs per page (default 6)
  -H, --header                 Enable page headers
  -F, --footer                 Enable page footers
  -n, --page-numbers           Enable page numbering in the footer area
  -w, --overwrite              Replace the output file if it already exists

Generate Aliases:
      --headers                Alias for --header
      --footers                Alias for --footer
      --paragraphs-min int     Alias for --min-paragraphs
      --paragraphs-max int     Alias for --max-paragraphs

Examples:
  mockpdf generate --pages 5 --output ./out/test.pdf
  mockpdf generate --pages 20 --seed 42 --layout report --output ./out/report-seeded.pdf
  mockpdf generate --pages 12 --title "Quarterly Test Report" --header --footer --page-numbers --output ./out/report.pdf
  mockpdf version

Use "mockpdf generate --help" for detailed flag descriptions and command-specific help.
Use "mockpdf [command] --help" for more information about a command.
`)
}

func writeGenerateHelp(w io.Writer) {
	fmt.Fprint(w, `Generate a synthetic PDF with configurable content.

Usage:
  mockpdf generate --pages <n> --output <file.pdf> [flags]

Flags:
  -p, --pages int              Number of pages to generate (required)
  -o, --output string          Output PDF path (required)
  -s, --seed int               Seed for deterministic generation
  -t, --title string           Logical document title
  -l, --layout string          Layout preset: report | manual | book | invoice (default "report")
  -P, --paper string           Paper size: A4 | Letter (default "A4")
  -m, --min-paragraphs int     Minimum paragraphs per page (default 2)
  -M, --max-paragraphs int     Maximum paragraphs per page (default 6)
  -H, --header                 Enable page headers
  -F, --footer                 Enable page footers
  -n, --page-numbers           Enable page numbering in the footer area
  -w, --overwrite              Replace the output file if it already exists
  -h, --help                   Show help for generate

Compatibility aliases:
      --headers               Alias for --header
      --footers               Alias for --footer
      --paragraphs-min int    Alias for --min-paragraphs
      --paragraphs-max int    Alias for --max-paragraphs
`)
}

func writeVersionHelp(w io.Writer) {
	fmt.Fprint(w, `Print the current MockPDF version.

Usage:
  mockpdf version
`)
}
