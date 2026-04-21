package layout

import (
	"fmt"
	"strings"
)

type Margins struct {
	Top    float64
	Right  float64
	Bottom float64
	Left   float64
}

type Paper struct {
	Name   string
	Width  float64
	Height float64
}

type Preset struct {
	Name                string
	DisplayName         string
	HeaderLabel         string
	FooterLabel         string
	TitleFont           string
	BodyFont            string
	HeaderFont          string
	FooterFont          string
	TitleSize           float64
	BodySize            float64
	HeaderSize          float64
	FooterSize          float64
	LineHeight          float64
	ParagraphSpacing    float64
	TitleSpacing        float64
	HeaderSpace         float64
	FooterSpace         float64
	Margins             Margins
	SentenceBudget      int
	SentenceVariance    int
	MinWordsPerSentence int
	MaxWordsPerSentence int
}

var presets = map[string]Preset{
	"report": {
		Name:                "report",
		DisplayName:         "Report",
		HeaderLabel:         "REPORT",
		FooterLabel:         "Synthetic report",
		TitleFont:           "Helvetica",
		BodyFont:            "Helvetica",
		HeaderFont:          "Helvetica",
		FooterFont:          "Helvetica",
		TitleSize:           20,
		BodySize:            11,
		HeaderSize:          9,
		FooterSize:          8.5,
		LineHeight:          5.2,
		ParagraphSpacing:    2.3,
		TitleSpacing:        4.5,
		HeaderSpace:         11,
		FooterSpace:         12,
		Margins:             Margins{Top: 20, Right: 18, Bottom: 20, Left: 18},
		SentenceBudget:      26,
		SentenceVariance:    4,
		MinWordsPerSentence: 7,
		MaxWordsPerSentence: 16,
	},
	"manual": {
		Name:                "manual",
		DisplayName:         "Manual",
		HeaderLabel:         "MANUAL",
		FooterLabel:         "Technical manual draft",
		TitleFont:           "Helvetica",
		BodyFont:            "Helvetica",
		HeaderFont:          "Courier",
		FooterFont:          "Courier",
		TitleSize:           18,
		BodySize:            10.5,
		HeaderSize:          8.5,
		FooterSize:          8,
		LineHeight:          5.0,
		ParagraphSpacing:    2.1,
		TitleSpacing:        4.0,
		HeaderSpace:         10,
		FooterSpace:         11,
		Margins:             Margins{Top: 18, Right: 18, Bottom: 18, Left: 18},
		SentenceBudget:      22,
		SentenceVariance:    4,
		MinWordsPerSentence: 6,
		MaxWordsPerSentence: 14,
	},
	"book": {
		Name:                "book",
		DisplayName:         "Book",
		HeaderLabel:         "BOOK",
		FooterLabel:         "Book proof",
		TitleFont:           "Times",
		BodyFont:            "Times",
		HeaderFont:          "Times",
		FooterFont:          "Times",
		TitleSize:           22,
		BodySize:            12,
		HeaderSize:          9,
		FooterSize:          8.5,
		LineHeight:          5.6,
		ParagraphSpacing:    2.5,
		TitleSpacing:        5.0,
		HeaderSpace:         10,
		FooterSpace:         12,
		Margins:             Margins{Top: 22, Right: 24, Bottom: 22, Left: 24},
		SentenceBudget:      28,
		SentenceVariance:    4,
		MinWordsPerSentence: 8,
		MaxWordsPerSentence: 17,
	},
	"invoice": {
		Name:                "invoice",
		DisplayName:         "Invoice",
		HeaderLabel:         "INVOICE",
		FooterLabel:         "Accounts payable copy",
		TitleFont:           "Helvetica",
		BodyFont:            "Helvetica",
		HeaderFont:          "Helvetica",
		FooterFont:          "Helvetica",
		TitleSize:           19,
		BodySize:            10.2,
		HeaderSize:          9,
		FooterSize:          8,
		LineHeight:          4.8,
		ParagraphSpacing:    1.9,
		TitleSpacing:        4.0,
		HeaderSpace:         11,
		FooterSpace:         12,
		Margins:             Margins{Top: 18, Right: 18, Bottom: 18, Left: 18},
		SentenceBudget:      18,
		SentenceVariance:    3,
		MinWordsPerSentence: 5,
		MaxWordsPerSentence: 12,
	},
}

func ResolvePreset(name string) (Preset, error) {
	normalized := strings.ToLower(strings.TrimSpace(name))
	if normalized == "" {
		normalized = "report"
	}

	preset, ok := presets[normalized]
	if !ok {
		return Preset{}, fmt.Errorf("invalid layout %q: supported values are report, manual, book, invoice", name)
	}

	return preset, nil
}

func ResolvePaper(name string) (Paper, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "a4":
		return Paper{Name: "A4", Width: 210, Height: 297}, nil
	case "letter":
		return Paper{Name: "Letter", Width: 215.9, Height: 279.4}, nil
	default:
		return Paper{}, fmt.Errorf("invalid paper %q: supported values are A4, Letter", name)
	}
}
