# MockPDF

**MockPDF** is a **Go-based CLI** for generating realistic dummy PDF files for **testing**, **demos**, and **benchmarks**.

The idea is simple: instead of manually creating sample documents, `mockpdf` generates configurable PDF files with a chosen number of pages, randomized lorem ipsum content, optional headers and footers, and other features useful for simulating real-world documents.

## Why this project exists

Many applications need synthetic PDF files to:

- test file upload and download flows
- validate PDF previews
- simulate OCR or parsing pipelines
- benchmark storage and compression performance
- test pagination, layout, and rendering
- create synthetic document datasets for development and QA

`mockpdf` is designed to cover exactly this use case with a CLI that is small, clear, scriptable, and easy to extend.

---

## Core features

- Generate PDF files with an **arbitrary number of pages**
- Fill pages with randomized **lorem ipsum-style text**
- Support **deterministic generation** using a seed
- Optional headers and footers
- Optional page numbering
- Support common paper formats such as **A4** and **Letter**
- Configurable output path from the command line
- CLI designed to be extended later with templates such as:
  - report
  - invoice
  - manual
  - book

---

## Main use cases

### 1. Test data generation
Create synthetic PDF files for automated tests, CI suites, and development environments.

### 2. Technical demos
Quickly prepare realistic-looking documents to demonstrate upload systems, PDF previews, or document analysis workflows.

### 3. Benchmarking
Generate large amounts of PDF files to measure the performance of pipelines, parsers, storage systems, or converters.

### 4. Stress testing
Check how services and applications behave with long documents, variable content density, and different layout options.

---

## Installation

### Build locally

```bash
git clone https://github.com/B4ck01/mockpdf.git
cd mockpdf
go build -o mockpdf ./cmd/mockpdf
```

### Run directly with Go

```bash
go run ./cmd/mockpdf --help
```

### Install via `go install`

```bash
go install github.com/B4ck01/mockpdf/cmd/mockpdf@latest
```

---

## Quick start

The main command used to generate a document is:

```bash
mockpdf generate [flags]
```

Minimal example:

```bash
mockpdf generate --pages 10 --output sample.pdf
```

---

## Available commands

### `generate`
Generate a new synthetic PDF file.

### `version`
Print the current CLI version.

### `help`
Display the general help message or the help for a specific command.

---

## General help

The application must support both `-h` and `--help` to display a full summary of all available commands.

Examples:

```bash
mockpdf -h
mockpdf --help
```

Expected example output:

```text
MockPDF - Generate realistic synthetic PDFs for tests, demos, and benchmarks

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
```

---

## Command examples

### Basic generation

```bash
mockpdf generate --pages 5 --output demo.pdf
```

### Basic generation with short flags

```bash
mockpdf generate -p 5 -o demo.pdf
```

### Deterministic generation with a seed

```bash
mockpdf generate --pages 20 --seed 42 --output seeded.pdf
```

### Generation with title and page numbers

```bash
mockpdf generate --pages 12 --title "Quarterly Report" --page-numbers --output report.pdf
```

### Generation with headers and footers

```bash
mockpdf generate --pages 8 --headers --footers --output formal.pdf
```

### Generation using Letter paper size

```bash
mockpdf generate --pages 15 --paper Letter --output us-letter.pdf
```

### Print the current version

```bash
mockpdf version
```
