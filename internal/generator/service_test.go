package generator

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type stubRenderer struct {
	payload []byte
	err     error
	calls   int
	lastDoc Document
}

func (s *stubRenderer) Render(doc Document) ([]byte, error) {
	s.calls++
	s.lastDoc = doc
	if s.err != nil {
		return nil, s.err
	}

	return append([]byte(nil), s.payload...), nil
}

func TestBuildDocumentIsDeterministic(t *testing.T) {
	t.Parallel()

	opts := Options{
		Pages:         3,
		Output:        "out.pdf",
		Seed:          42,
		SeedSet:       true,
		Title:         "Quarterly Test Report",
		Layout:        "manual",
		Paper:         "Letter",
		MinParagraphs: 2,
		MaxParagraphs: 4,
		Header:        true,
		Footer:        true,
		PageNumbers:   true,
	}

	documentA, err := BuildDocument(opts, 42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	documentB, err := BuildDocument(opts, 42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !reflect.DeepEqual(documentA, documentB) {
		t.Fatalf("expected deterministic documents, got %#v and %#v", documentA, documentB)
	}
}

func TestBuildDocumentChangesWithDifferentSeeds(t *testing.T) {
	t.Parallel()

	opts := Options{
		Pages:         2,
		Output:        "out.pdf",
		Layout:        "report",
		Paper:         "A4",
		MinParagraphs: 2,
		MaxParagraphs: 3,
	}

	documentA, err := BuildDocument(opts, 11)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	documentB, err := BuildDocument(opts, 12)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if reflect.DeepEqual(documentA, documentB) {
		t.Fatalf("expected different documents for different seeds")
	}
}

func TestServiceGenerateWritesOutputFile(t *testing.T) {
	renderer := &stubRenderer{payload: []byte("%PDF-stub")}
	service := NewService(renderer)

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "fixtures", "sample.pdf")

	result, err := service.Generate(Options{
		Pages:         2,
		Output:        outputPath,
		Seed:          99,
		SeedSet:       true,
		Layout:        "report",
		Paper:         "A4",
		MinParagraphs: 2,
		MaxParagraphs: 3,
		Header:        true,
		PageNumbers:   true,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if renderer.calls != 1 {
		t.Fatalf("expected renderer to be called once, got %d", renderer.calls)
	}

	onDisk, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("expected output file to exist, got %v", err)
	}

	if !bytes.Equal(onDisk, renderer.payload) {
		t.Fatalf("expected output payload %q, got %q", renderer.payload, onDisk)
	}

	if result.Seed != 99 || result.Pages != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestServiceGenerateRespectsOverwriteFlag(t *testing.T) {
	renderer := &stubRenderer{payload: []byte("%PDF-stub")}
	service := NewService(renderer)

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "sample.pdf")
	if err := os.WriteFile(outputPath, []byte("existing"), 0o644); err != nil {
		t.Fatalf("failed to create existing output file: %v", err)
	}

	_, err := service.Generate(Options{
		Pages:         1,
		Output:        outputPath,
		Layout:        "report",
		Paper:         "A4",
		MinParagraphs: 2,
		MaxParagraphs: 3,
	})
	if err == nil {
		t.Fatal("expected overwrite error, got nil")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected overwrite error, got %v", err)
	}

	_, err = service.Generate(Options{
		Pages:         1,
		Output:        outputPath,
		Layout:        "report",
		Paper:         "A4",
		MinParagraphs: 2,
		MaxParagraphs: 3,
		Overwrite:     true,
	})
	if err != nil {
		t.Fatalf("expected overwrite to succeed, got %v", err)
	}
}
