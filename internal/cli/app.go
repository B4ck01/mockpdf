package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/B4ck01/mockpdf/internal/generator"
	"github.com/B4ck01/mockpdf/internal/pdf"
)

type VersionInfo struct {
	Version   string
	Commit    string
	BuildDate string
	GoVersion string
}

type GeneratorService interface {
	Generate(generator.Options) (generator.Result, error)
}

type App struct {
	stdout  io.Writer
	stderr  io.Writer
	version VersionInfo
	service GeneratorService
}

func NewApp(stdout, stderr io.Writer, version VersionInfo, service GeneratorService) *App {
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}
	if service == nil {
		service = generator.NewService(pdf.NewRenderer())
	}

	return &App{
		stdout:  stdout,
		stderr:  stderr,
		version: version,
		service: service,
	}
}

func (a *App) Run(args []string) int {
	if len(args) == 0 {
		writeRootHelp(a.stdout)
		return 0
	}

	switch args[0] {
	case "-h", "--help":
		writeRootHelp(a.stdout)
		return 0
	case "help":
		return a.runHelp(args[1:])
	case "version":
		return a.runVersion(args[1:])
	case "generate":
		return a.runGenerate(args[1:])
	default:
		fmt.Fprintf(a.stderr, "unknown command %q\n\n", args[0])
		writeRootHelp(a.stderr)
		return 1
	}
}

func (a *App) runHelp(args []string) int {
	if len(args) == 0 {
		writeRootHelp(a.stdout)
		return 0
	}
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		writeRootHelp(a.stdout)
		return 0
	}
	if len(args) > 1 {
		fmt.Fprintln(a.stderr, "help accepts at most one command")
		return 1
	}

	switch args[0] {
	case "help":
		writeRootHelp(a.stdout)
	case "generate":
		writeGenerateHelp(a.stdout)
	case "version":
		writeVersionHelp(a.stdout)
	default:
		fmt.Fprintf(a.stderr, "unknown help topic %q\n", args[0])
		return 1
	}

	return 0
}

func (a *App) runVersion(args []string) int {
	if len(args) > 0 {
		if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
			writeVersionHelp(a.stdout)
			return 0
		}

		fmt.Fprintf(a.stderr, "unexpected arguments for version: %s\n\n", strings.Join(args, " "))
		writeVersionHelp(a.stderr)
		return 1
	}

	fmt.Fprintf(a.stdout, "MockPDF %s\n", defaultString(a.version.Version, "dev"))
	fmt.Fprintf(a.stdout, "commit: %s\n", defaultString(a.version.Commit, "unknown"))
	fmt.Fprintf(a.stdout, "built: %s\n", defaultString(a.version.BuildDate, "unknown"))
	if a.version.GoVersion != "" {
		fmt.Fprintf(a.stdout, "go: %s\n", a.version.GoVersion)
	}

	return 0
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}

	return value
}
