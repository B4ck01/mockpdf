package generator

import (
	"strings"
	"testing"
)

func TestOptionsValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		opts    Options
		wantErr string
	}{
		{
			name: "valid options",
			opts: validOptions(),
		},
		{
			name: "missing pages",
			opts: func() Options {
				opts := validOptions()
				opts.Pages = 0
				return opts
			}(),
			wantErr: "--pages must be greater than zero",
		},
		{
			name: "missing output",
			opts: func() Options {
				opts := validOptions()
				opts.Output = ""
				return opts
			}(),
			wantErr: "--output is required",
		},
		{
			name: "invalid paragraph range",
			opts: func() Options {
				opts := validOptions()
				opts.MinParagraphs = 5
				opts.MaxParagraphs = 2
				return opts
			}(),
			wantErr: "--min-paragraphs cannot be greater than --max-paragraphs",
		},
		{
			name: "invalid layout",
			opts: func() Options {
				opts := validOptions()
				opts.Layout = "slides"
				return opts
			}(),
			wantErr: "supported values are report, manual, book, invoice",
		},
		{
			name: "invalid paper",
			opts: func() Options {
				opts := validOptions()
				opts.Paper = "A3"
				return opts
			}(),
			wantErr: "supported values are A4, Letter",
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			err := test.opts.Validate()
			if test.wantErr == "" && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if test.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", test.wantErr)
				}
				if !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("expected error containing %q, got %v", test.wantErr, err)
				}
			}
		})
	}
}

func validOptions() Options {
	return Options{
		Pages:         2,
		Output:        "out.pdf",
		Layout:        "report",
		Paper:         "A4",
		MinParagraphs: 2,
		MaxParagraphs: 4,
	}
}
