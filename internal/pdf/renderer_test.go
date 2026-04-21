package pdf

import (
	"bytes"
	"testing"

	"github.com/B4ck01/mockpdf/internal/generator"
)

func TestRendererRenderProducesPDFContent(t *testing.T) {
	t.Parallel()

	opts := generator.Options{
		Pages:         4,
		Output:        "ignored.pdf",
		Seed:          77,
		SeedSet:       true,
		Title:         "Synthetic Manual",
		Layout:        "manual",
		Paper:         "A4",
		MinParagraphs: 2,
		MaxParagraphs: 3,
		Header:        true,
		Footer:        true,
		PageNumbers:   true,
	}

	document, err := generator.BuildDocument(opts, 77)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	payload, err := NewRenderer().Render(document)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !bytes.HasPrefix(payload, []byte("%PDF")) {
		t.Fatalf("expected a PDF header, got %q", payload[:8])
	}
	if !bytes.Contains(payload, []byte("Synthetic Manual")) {
		t.Fatalf("expected PDF to contain the title, got %q", payload)
	}
	if got := bytes.Count(payload, []byte("Page ")); got != 4 {
		t.Fatalf("expected 4 page-number labels, got %d", got)
	}
}

func TestRendererRenderIsDeterministic(t *testing.T) {
	t.Parallel()

	opts := generator.Options{
		Pages:         2,
		Output:        "ignored.pdf",
		Seed:          1234,
		SeedSet:       true,
		Layout:        "book",
		Paper:         "Letter",
		MinParagraphs: 2,
		MaxParagraphs: 4,
		Header:        true,
		PageNumbers:   true,
	}

	document, err := generator.BuildDocument(opts, 1234)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	renderer := NewRenderer()
	first, err := renderer.Render(document)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	second, err := renderer.Render(document)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !bytes.Equal(first, second) {
		t.Fatal("expected deterministic PDF bytes for identical input")
	}
}
