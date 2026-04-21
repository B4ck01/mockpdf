package cli

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/B4ck01/mockpdf/internal/generator"
)

type fakeGeneratorService struct {
	result generator.Result
	err    error
	calls  int
	last   generator.Options
}

func (f *fakeGeneratorService) Generate(opts generator.Options) (generator.Result, error) {
	f.calls++
	f.last = opts
	if f.err != nil {
		return generator.Result{}, f.err
	}

	if f.result.OutputPath == "" {
		f.result.OutputPath = opts.Output
	}
	if f.result.Pages == 0 {
		f.result.Pages = opts.Pages
	}
	if f.result.Seed == 0 && opts.SeedSet {
		f.result.Seed = opts.Seed
	}

	return f.result, nil
}

func TestRootHelpListsCommands(t *testing.T) {
	var stdout bytes.Buffer
	app := NewApp(&stdout, &bytes.Buffer{}, VersionInfo{}, &fakeGeneratorService{})

	if code := app.Run(nil); code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	output := stdout.String()
	for _, expected := range []string{"generate", "version", "help"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected root help to contain %q, got %q", expected, output)
		}
	}
	for _, expected := range []string{"-p, --pages", "-o, --output", "-s, --seed", "-l, --layout", "-n, --page-numbers", "-w, --overwrite"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected root help to contain %q, got %q", expected, output)
		}
	}
}

func TestGenerateHelpShowsFlags(t *testing.T) {
	var stdout bytes.Buffer
	app := NewApp(&stdout, &bytes.Buffer{}, VersionInfo{}, &fakeGeneratorService{})

	if code := app.Run([]string{"generate", "--help"}); code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	output := stdout.String()
	for _, expected := range []string{"-p, --pages", "-o, --output", "-s, --seed", "-P, --paper", "-w, --overwrite"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected generate help to contain %q, got %q", expected, output)
		}
	}
}

func TestHelpCommandSupportsHelpFlags(t *testing.T) {
	testCases := [][]string{
		{"help", "-h"},
		{"help", "--help"},
	}

	for _, args := range testCases {
		var stdout bytes.Buffer
		var stderr bytes.Buffer
		app := NewApp(&stdout, &stderr, VersionInfo{}, &fakeGeneratorService{})

		if code := app.Run(args); code != 0 {
			t.Fatalf("expected exit code 0 for %v, got %d with stderr %q", args, code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "Available Commands:") {
			t.Fatalf("expected root help for %v, got %q", args, stdout.String())
		}
	}
}

func TestGenerateRequiresPagesAndOutput(t *testing.T) {
	var stderr bytes.Buffer
	app := NewApp(&bytes.Buffer{}, &stderr, VersionInfo{}, &fakeGeneratorService{})

	if code := app.Run([]string{"generate", "--output", "out.pdf"}); code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}

	if !strings.Contains(stderr.String(), "--pages must be greater than zero") {
		t.Fatalf("expected validation error, got %q", stderr.String())
	}
}

func TestGenerateNormalizesCompatibilityAliases(t *testing.T) {
	service := &fakeGeneratorService{
		result: generator.Result{OutputPath: "out.pdf", Pages: 2, Seed: 42},
	}

	var stdout bytes.Buffer
	app := NewApp(&stdout, &bytes.Buffer{}, VersionInfo{}, service)

	args := []string{
		"generate",
		"--pages", "2",
		"--output", "out.pdf",
		"--seed", "42",
		"--headers",
		"--footers",
		"--paragraphs-min", "3",
		"--paragraphs-max", "5",
	}

	if code := app.Run(args); code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	if service.calls != 1 {
		t.Fatalf("expected generator service to be called once, got %d", service.calls)
	}
	if !service.last.Header || !service.last.Footer {
		t.Fatalf("expected header and footer to be enabled, got %+v", service.last)
	}
	if service.last.MinParagraphs != 3 || service.last.MaxParagraphs != 5 {
		t.Fatalf("expected compatibility aliases to be normalized, got %+v", service.last)
	}
	if !strings.Contains(stdout.String(), "Generated 2-page PDF") {
		t.Fatalf("expected success message, got %q", stdout.String())
	}
}

func TestGenerateAcceptsShortFlags(t *testing.T) {
	service := &fakeGeneratorService{
		result: generator.Result{OutputPath: "short.pdf", Pages: 2, Seed: 42},
	}

	var stdout bytes.Buffer
	app := NewApp(&stdout, &bytes.Buffer{}, VersionInfo{}, service)

	args := []string{
		"generate",
		"-p", "2",
		"-o", "short.pdf",
		"-s", "42",
		"-t", "Short Flags",
		"-l", "manual",
		"-P", "Letter",
		"-m", "3",
		"-M", "5",
		"-H",
		"-F",
		"-n",
		"-w",
	}

	if code := app.Run(args); code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	if service.calls != 1 {
		t.Fatalf("expected generator service to be called once, got %d", service.calls)
	}
	if service.last.Pages != 2 || service.last.Output != "short.pdf" || service.last.Seed != 42 {
		t.Fatalf("expected short flags to populate core fields, got %+v", service.last)
	}
	if service.last.Title != "Short Flags" || service.last.Layout != "manual" || service.last.Paper != "Letter" {
		t.Fatalf("expected short flags to populate string options, got %+v", service.last)
	}
	if service.last.MinParagraphs != 3 || service.last.MaxParagraphs != 5 {
		t.Fatalf("expected short flags to populate paragraph range, got %+v", service.last)
	}
	if !service.last.Header || !service.last.Footer || !service.last.PageNumbers || !service.last.Overwrite {
		t.Fatalf("expected short flags to enable boolean options, got %+v", service.last)
	}
	if !service.last.SeedSet {
		t.Fatalf("expected short seed flag to mark SeedSet, got %+v", service.last)
	}
	if !strings.Contains(stdout.String(), "Generated 2-page PDF") {
		t.Fatalf("expected success message, got %q", stdout.String())
	}
}

func TestVersionCommandPrintsBuildMetadata(t *testing.T) {
	var stdout bytes.Buffer
	app := NewApp(&stdout, &bytes.Buffer{}, VersionInfo{
		Version:   "1.0.0",
		Commit:    "abc123",
		BuildDate: "2026-04-21T10:00:00Z",
		GoVersion: "go1.26.2",
	}, &fakeGeneratorService{})

	if code := app.Run([]string{"version"}); code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	for _, expected := range []string{
		"MockPDF 1.0.0",
		"commit: abc123",
		"built: 2026-04-21T10:00:00Z",
		"go: go1.26.2",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Fatalf("expected version output to contain %q, got %q", expected, stdout.String())
		}
	}
}

func TestGeneratePropagatesServiceErrors(t *testing.T) {
	service := &fakeGeneratorService{err: fmt.Errorf("disk full")}
	var stderr bytes.Buffer
	app := NewApp(&bytes.Buffer{}, &stderr, VersionInfo{}, service)

	if code := app.Run([]string{"generate", "--pages", "1", "--output", "out.pdf"}); code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}

	if !strings.Contains(stderr.String(), "generate failed: disk full") {
		t.Fatalf("expected generator failure message, got %q", stderr.String())
	}
}
