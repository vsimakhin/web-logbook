package pdfexport

import (
	"testing"

	"github.com/vsimakhin/web-logbook/internal/models"
)

func TestCustomFieldCategoryLogbookHeaders(t *testing.T) {
	pdfHeaders := models.ColumnsHeader{
		Departure: "DEPARTURE",
		SPT:       "SINGLE PILOT TIME",
		Total:     "TOTAL TIME",
		Landings:  "LANDINGS",
		Remarks:   "REMARKS",
	}
	renamed := models.ColumnsHeader{
		Departure: "From",
		SPT:       "Single Pilot",
		Total:     "Total",
		LandDay:   "Day LDG",
		Landings:  "LDG",
		FSTD:      "Simulator",
		Remarks:   "Remarks",
	}

	tests := []struct {
		name        string
		headers     models.ColumnsHeader
		category    string
		pdfCategory string
		want        string
	}{
		{"renamed category", renamed, "LDG", "", "LANDINGS"},
		{"another renamed category", renamed, "From", "", "DEPARTURE"},
		{"case and spaces in the category", renamed, "  ldg ", "", "LANDINGS"},
		{"case and spaces in the logbook header", models.ColumnsHeader{Landings: " Ldg "}, "LDG", "", "LANDINGS"},
		{"built-in name of a renamed category", renamed, "Landings", "", "LANDINGS"},
		{"category that is not renamed", renamed, "Single Pilot", "", "SINGLE PILOT TIME"},
		{"user-defined category", renamed, "Water Operations", "", "Water Operations"},
		{"custom category", renamed, "Custom", "", "Custom"},
		{"empty category", renamed, "", "", ""},
		{"header of a column is not a category", renamed, "Day LDG", "", "Day LDG"},
		{"renamed category without a PDF header", renamed, "Simulator", "", "Simulator"},
		{"explicit PDF category", renamed, "Water Operations", "WATER OPS", "WATER OPS"},
		{"explicit PDF category wins over a renamed category", renamed, "LDG", "WATER OPS", "WATER OPS"},
		{"explicit PDF category with a renamed name", renamed, "Water Operations", "LDG", "LANDINGS"},
		{"no logbook headers, renamed category", models.ColumnsHeader{}, "LDG", "", "LDG"},
		{"no logbook headers, built-in name", models.ColumnsHeader{}, "landings", "", "LANDINGS"},
		{"no logbook headers, PDF header", models.ColumnsHeader{}, "Total Time", "", "TOTAL TIME"},
		{"no logbook headers, empty category", models.ColumnsHeader{}, "", "", ""},
		// the first match in the order of the standard categories wins, as in matchCategoryKey (PDFPageLayout.jsx)
		{"swapped names, earlier renamed category", models.ColumnsHeader{Total: "Landings", Landings: "Total"}, "Landings", "", "TOTAL TIME"},
		{"swapped names, earlier built-in name", models.ColumnsHeader{Total: "Landings", Landings: "Total"}, "Total", "", "TOTAL TIME"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exp := &PDFExporter{
				Format:         PDFA4,
				Export:         models.ExportPDF{Headers: pdfHeaders},
				LogbookHeaders: tt.headers,
				CustomFields: []models.CustomField{
					{UUID: "cf", Name: "Water", Type: "number", Category: tt.category, PDFCategory: tt.pdfCategory},
				},
			}
			exp.Export.TableProfile.TableColumns = []string{customPrefix + "cf"}

			exp.buildLayout()

			for _, c := range exp.layout {
				if c.Field == customPrefix+"cf" {
					if c.Category != tt.want {
						t.Errorf("Category = %q, want %q", c.Category, tt.want)
					}
					return
				}
			}
			t.Fatal("the custom field column is not in the layout")
		})
	}
}
