package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/B4ck01/mockpdf/internal/layout"
	"github.com/B4ck01/mockpdf/internal/lorem"
)

type Renderer interface {
	Render(Document) ([]byte, error)
}

type Service struct {
	renderer Renderer
}

type Result struct {
	OutputPath string
	Seed       int64
	Pages      int
}

type Document struct {
	Title         string
	Layout        layout.Preset
	Paper         layout.Paper
	Seed          int64
	HeaderEnabled bool
	FooterEnabled bool
	PageNumbers   bool
	Pages         []Page
}

type Page struct {
	Number     int
	Title      string
	Header     string
	Footer     string
	Paragraphs []string
}

func NewService(renderer Renderer) *Service {
	return &Service{renderer: renderer}
}

func BuildDocument(opts Options, seed int64) (Document, error) {
	normalized := opts.Normalized()
	if err := normalized.Validate(); err != nil {
		return Document{}, err
	}

	preset, err := layout.ResolvePreset(normalized.Layout)
	if err != nil {
		return Document{}, err
	}

	paper, err := layout.ResolvePaper(normalized.Paper)
	if err != nil {
		return Document{}, err
	}

	text := lorem.New(seed)
	headerText := buildHeaderText(normalized.Title, preset)
	footerText := buildFooterText(normalized.Title, preset)
	pages := make([]Page, 0, normalized.Pages)

	for pageNumber := 1; pageNumber <= normalized.Pages; pageNumber++ {
		paragraphCount := text.IntBetween(normalized.MinParagraphs, normalized.MaxParagraphs)
		sentenceBudget := preset.SentenceBudget + text.IntBetween(-preset.SentenceVariance, preset.SentenceVariance)
		if pageNumber == 1 && normalized.Title != "" {
			sentenceBudget -= 2
		}
		if sentenceBudget < paragraphCount {
			sentenceBudget = paragraphCount
		}

		distribution := distributeSentenceBudget(text, paragraphCount, sentenceBudget)
		paragraphs := make([]string, 0, paragraphCount)
		for _, sentenceCount := range distribution {
			paragraphs = append(paragraphs, text.Paragraph(sentenceCount, preset.MinWordsPerSentence, preset.MaxWordsPerSentence))
		}

		page := Page{
			Number:     pageNumber,
			Paragraphs: paragraphs,
		}

		if pageNumber == 1 && normalized.Title != "" {
			page.Title = normalized.Title
		}
		if normalized.Header {
			page.Header = headerText
		}
		if normalized.Footer {
			page.Footer = footerText
		}

		pages = append(pages, page)
	}

	return Document{
		Title:         normalized.Title,
		Layout:        preset,
		Paper:         paper,
		Seed:          seed,
		HeaderEnabled: normalized.Header,
		FooterEnabled: normalized.Footer,
		PageNumbers:   normalized.PageNumbers,
		Pages:         pages,
	}, nil
}

func (s *Service) Generate(opts Options) (Result, error) {
	if s.renderer == nil {
		return Result{}, fmt.Errorf("generate failed: renderer is not configured")
	}

	normalized := opts.Normalized()
	if err := normalized.Validate(); err != nil {
		return Result{}, err
	}

	if err := prepareOutputPath(normalized.Output, normalized.Overwrite); err != nil {
		return Result{}, err
	}

	seed := normalized.Seed
	if !normalized.SeedSet {
		seed = time.Now().UnixNano()
	}

	document, err := BuildDocument(normalized, seed)
	if err != nil {
		return Result{}, err
	}

	payload, err := s.renderer.Render(document)
	if err != nil {
		return Result{}, err
	}

	if err := os.WriteFile(normalized.Output, payload, 0o644); err != nil {
		return Result{}, fmt.Errorf("write output file: %w", err)
	}

	return Result{
		OutputPath: normalized.Output,
		Seed:       seed,
		Pages:      normalized.Pages,
	}, nil
}

func distributeSentenceBudget(text *lorem.Generator, paragraphCount, budget int) []int {
	if paragraphCount <= 0 {
		return nil
	}
	if budget < paragraphCount {
		budget = paragraphCount
	}

	counts := make([]int, paragraphCount)
	base := budget / paragraphCount
	extra := budget % paragraphCount

	for i := range counts {
		counts[i] = base
	}

	permutation := text.Permutation(paragraphCount)
	for i := 0; i < extra; i++ {
		counts[permutation[i%len(permutation)]]++
	}

	for i := 0; i < len(permutation); i++ {
		from := permutation[i]
		to := permutation[len(permutation)-1-i]
		if from != to && counts[from] > 1 && text.IntBetween(0, 1) == 1 {
			counts[from]--
			counts[to]++
		}
	}

	return counts
}

func prepareOutputPath(path string, overwrite bool) error {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return fmt.Errorf("--output is required")
	}

	info, err := os.Stat(trimmed)
	switch {
	case err == nil && info.IsDir():
		return fmt.Errorf("output path %q is a directory", trimmed)
	case err == nil && !overwrite:
		return fmt.Errorf("output file %q already exists; use --overwrite to replace it", trimmed)
	case err == nil:
		// Existing file is acceptable when overwrite is enabled.
	case !os.IsNotExist(err):
		return fmt.Errorf("inspect output path %q: %w", trimmed, err)
	}

	dir := filepath.Dir(trimmed)
	if dir == "." {
		return nil
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create output directory %q: %w", dir, err)
	}

	return nil
}

func buildHeaderText(title string, preset layout.Preset) string {
	if strings.TrimSpace(title) != "" {
		return title
	}

	return fmt.Sprintf("MockPDF %s", preset.HeaderLabel)
}

func buildFooterText(title string, preset layout.Preset) string {
	if strings.TrimSpace(title) != "" {
		return fmt.Sprintf("%s | %s", preset.DisplayName, title)
	}

	return fmt.Sprintf("MockPDF | %s", preset.FooterLabel)
}
