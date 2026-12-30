package pdfexport

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func newTestPDFExporter(t *testing.T) *PDFExporter {
	t.Helper()
	exp := &PDFExporter{Format: PDFA4}
	if err := exp.initPDF(); err != nil {
		t.Fatalf("initPDF failed: %v", err)
	}
	return exp
}

func TestFitRemarksText(t *testing.T) {
	exp := newTestPDFExporter(t)
	usableW := func(w float64) float64 {
		cw := w - 2*exp.pdf.GetCellMargin()
		if cw <= 0 {
			return w * 0.95
		}
		return cw
	}

	tests := []struct {
		name         string
		width        float64
		input        string
		wantExact    float64 // > 0 if exact font size expected
		wantMin      float64 // > 0 if lower bound expected
		wantMax      float64 // > 0 if upper bound expected
		wantTruncate bool
	}{
		{
			name:      "empty string keeps body font size",
			width:     33.8,
			input:     "",
			wantExact: BodyFontSize,
		},
		{
			name:      "short remark fits at body font size",
			width:     33.8,
			input:     "Local flight",
			wantExact: BodyFontSize,
		},
		{
			name:    "slightly overflowing remark scales smoothly instead of dropping 2pt",
			width:   40.0,
			input:   "Cross country navigation training flight",
			wantMin: 7.0,
			wantMax: 7.9,
		},
		{
			name:      "similar length remark fitting at 8pt when column is wide enough",
			width:     40.0,
			input:     "Local pattern work and touch-and-go",
			wantExact: BodyFontSize,
		},
		{
			name:         "very long remark clamps to min font and truncates",
			width:        33.8,
			input:        strings.Repeat("Very long remark text ", 8),
			wantExact:    minRemarksFontSize,
			wantTruncate: true,
		},
		{
			name:         "utf8 remark truncates without breaking runes",
			width:        20.0,
			input:        strings.Repeat("Test flight over city ", 4),
			wantExact:    minRemarksFontSize,
			wantTruncate: true,
		},
		{
			name:         "very narrow column does not panic or loop",
			width:        2.0,
			input:        "Remark",
			wantExact:    minRemarksFontSize,
			wantTruncate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSize, gotText := exp.fitRemarksText(tt.width, tt.input)

			if tt.wantExact > 0 && gotSize != tt.wantExact {
				t.Errorf("fitRemarksText(%v, %q) fontSize = %v, want %v", tt.width, tt.input, gotSize, tt.wantExact)
			}
			if tt.wantMin > 0 && gotSize < tt.wantMin {
				t.Errorf("fitRemarksText(%v, %q) fontSize = %v, want >= %v", tt.width, tt.input, gotSize, tt.wantMin)
			}
			if tt.wantMax > 0 && gotSize > tt.wantMax {
				t.Errorf("fitRemarksText(%v, %q) fontSize = %v, want <= %v", tt.width, tt.input, gotSize, tt.wantMax)
			}
			if tt.wantTruncate && !strings.HasSuffix(gotText, "...") {
				t.Errorf("fitRemarksText(%v, %q) text = %q, expected '...' suffix", tt.width, tt.input, gotText)
			}
			if !tt.wantTruncate && gotText != tt.input {
				t.Errorf("fitRemarksText(%v, %q) text = %q, want untruncated %q", tt.width, tt.input, gotText, tt.input)
			}
			if !utf8.ValidString(gotText) {
				t.Errorf("fitRemarksText(%v, %q) produced invalid UTF-8: %q", tt.width, tt.input, gotText)
			}

			if tt.width > 5.0 && gotText != "" {
				exp.pdf.SetFont(fontRegular, "", gotSize)
				if w := exp.pdf.GetStringWidth(gotText); w > usableW(tt.width) {
					t.Errorf("rendered width %v exceeds usable cell width %v", w, usableW(tt.width))
				}
			}
		})
	}
}
