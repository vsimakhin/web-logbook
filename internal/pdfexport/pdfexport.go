package pdfexport

import (
	"bytes"
	"embed"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"
	"codeberg.org/go-pdf/fpdf/contrib/gofpdi"
	"github.com/vsimakhin/web-logbook/internal/models"
)

// Constants for page formats
const (
	PDFA4 string = "A4"
	PDFA5 string = "A5"
)

// Constants for fonts
const (
	fontBold    string = "LiberationSansNarrow-Bold"
	fontRegular string = "LiberationSansNarrow-Regular"
	fontB612    string = "B612Mono-Regular"
)

// Constants for title page
const (
	Title   string = "PILOT LOGBOOK"
	Name    string = "HOLDER'S NAME:"
	License string = "LICENSE NUMBER:"
	Address string = "ADDRESS:"
)

// Contstants for footer
const (
	FooterThisPage     string = "TOTAL THIS PAGE"
	FooterPreviousPage string = "TOTAL FROM PREVIOUS PAGES"
	FooterTotalTime    string = "TOTAL TIME"
)

// colors
type Color struct{ r, g, b int }

func NewColor(r, g, b int) Color {
	return Color{r: r, g: g, b: b}
}

func EmptyTotals() models.FlightRecord {
	return models.FlightRecord{}
}

var HeaderBG = NewColor(217, 217, 217)
var HeaderText = NewColor(0, 0, 0)
var BodyFillBG = NewColor(228, 228, 228)
var BodyText = NewColor(0, 0, 0)

// Constants for font sizes
const (
	HeaderFontSize        float64 = 8
	BodyFontSize          float64 = 8
	minRemarksFontSize    float64 = BodyFontSize - 3
	SignatureFontSize     float64 = 6
	PageNumberFontSize    float64 = 6
	TitlePageMainFontSize float64 = 20
	TitlePageInfoFontSize float64 = 15
)

const CheckSymbol string = "✓"

//go:embed font/*
var content embed.FS

// Headers and columns for the logbook
type Headers struct {
	header1 []string
	header2 []string
	header3 []string
}

type ColumnWidths struct {
	w1 []float64
	w2 []float64
	w3 []float64
	w4 []float64
}

// PDFExporter is a struct for exporting logbook to PDF
type PDFExporter struct {
	Format string

	OwnerName      string
	LicenseNumber  string
	Address        string
	Signature      string
	SignatureImage string

	Export models.ExportPDF

	pageBreaks []string

	totalPage     models.FlightRecord
	totalPrevious models.FlightRecord
	totalTime     models.FlightRecord

	pdf *fpdf.Fpdf

	rowCounter      int
	pageCounter     int
	signatureBlockX float64
	signatureBlockY float64

	CustomFields []models.CustomField

	layout    []pdfColumn
	rowCustom map[string]string

	// custom field totals: keyed by CustomField UUID
	customTotalPage     map[string]int
	customTotalPrevious map[string]int
	customTotalTime     map[string]int

	// which footer row is currently being printed ("TOTAL THIS PAGE" / etc.)
	// set by printA4Total / printA5Total before iterating columns, so that
	// custom-field total-funcs can pick the right accumulator.
	currentFooterRow string
}

// NewPDFExporter creates a new PDFExporter object
func NewPDFExporter(format, ownerName, licenseNumber, address,
	signature, signatureImage string, exportConfig models.ExportPDF,
	previousExperience models.FlightRecord) (*PDFExporter, error) {

	pdfExporter := &PDFExporter{
		Format: format,

		OwnerName:      ownerName,
		LicenseNumber:  licenseNumber,
		Address:        address,
		Signature:      signature,
		SignatureImage: signatureImage,

		Export: exportConfig,

		totalPrevious: models.CalculateTotals(EmptyTotals(), previousExperience),
		totalTime:     models.CalculateTotals(EmptyTotals(), previousExperience),

		customTotalPage:     map[string]int{},
		customTotalPrevious: map[string]int{},
		customTotalTime:     map[string]int{},
	}

	err := pdfExporter.init()
	if err != nil {
		return nil, err
	}

	return pdfExporter, nil
}

// init initializes the PDFExporter object
func (p *PDFExporter) init() error {
	// check if we have a right format
	if p.Format != PDFA4 && p.Format != PDFA5 {
		return fmt.Errorf("wrong format %s", p.Format)
	}

	p.pageBreaks = strings.Split(p.Export.PageBreaks, ",")

	if !p.Export.IncludeSignature {
		p.SignatureImage = ""
	}

	return nil
}

// initPDF initializes the PDF object
func (p *PDFExporter) initPDF() error {
	// init pdf object
	switch p.Format {
	case PDFA4:
		p.pdf = fpdf.New("L", "mm", "A4", "")
	case PDFA5:
		p.pdf = fpdf.New("L", "mm", "A5", "")
	}

	// page configuration
	p.pdf.SetAutoPageBreak(true, 5)

	// load fonts
	err := p.loadFonts()
	if err != nil {
		return err
	}

	// try to load a signature
	err = p.loadSignature()
	if err != nil {
		// just print error message, we can continue without signature
		fmt.Println(err)
	}

	p.pdf.SetLineWidth(.2)

	return nil
}

// loadFonts loads fonts for the PDF
func (p *PDFExporter) loadFonts() error {
	fonts := []string{fontRegular, fontBold, fontB612}

	for _, font := range fonts {
		fontBytes, err := content.ReadFile(fmt.Sprintf("font/%s.ttf", font))
		if err != nil {
			return fmt.Errorf("failed to read font file: %v", err)
		}

		p.pdf.AddUTF8FontFromBytes(font, "", fontBytes)
	}

	return nil
}

// trimPNG decodes a PNG from src, crops away fully-transparent border pixels
// (the empty canvas area around a hand-drawn signature), and re-encodes it.
// If the image is completely transparent or any step fails the original bytes
// are returned unchanged.
func trimPNG(src []byte) []byte {
	img, err := png.Decode(bytes.NewReader(src))
	if err != nil {
		return src
	}

	bounds := img.Bounds()
	minX, minY := bounds.Max.X, bounds.Max.Y
	maxX, maxY := bounds.Min.X, bounds.Min.Y

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a > 0 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}

	// fully transparent — return as-is
	if minX > maxX || minY > maxY {
		return src
	}

	type subImager interface {
		SubImage(r image.Rectangle) image.Image
	}
	si, ok := img.(subImager)
	if !ok {
		return src
	}
	cropped := si.SubImage(image.Rect(minX-30, minY-30, maxX+31, maxY+31).Intersect(bounds))

	var buf bytes.Buffer
	if err := png.Encode(&buf, cropped); err != nil {
		return src
	}
	return buf.Bytes()
}

// loadSignature register PNG image with signature in a pdf file
func (p *PDFExporter) loadSignature() error {
	if p.SignatureImage != "" {
		unbased, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(p.SignatureImage, "data:image/png;base64,", ""))
		if err != nil {
			err = fmt.Errorf("error adding signature image to the pdf file - %s, continue without signature", err)
			p.SignatureImage = ""
			return err
		}

		r := bytes.NewReader(trimPNG(unbased))
		p.pdf.RegisterImageReader("signature", "png", r)
	}

	return nil
}

// titlePage prints title page
func (p *PDFExporter) titlePage() {

	type XY struct {
		x float64
		y float64
	}

	coord := map[string]map[string]XY{
		PDFA4: {
			Title:   {x: 95, y: 60},
			Name:    {x: 65, y: 150},
			License: {x: 65, y: 157},
			Address: {x: 65, y: 164},
		},
		PDFA5: {
			Title:   {x: 55, y: 60},
			Name:    {x: 25, y: 100},
			License: {x: 25, y: 107},
			Address: {x: 25, y: 114},
		},
	}

	if len(p.Export.CustomTitleBlob) != 0 {
		p.printCustomTitle()
		return
	}

	p.pdf.AddPage()
	p.pdf.SetFont(fontBold, "", TitlePageMainFontSize)
	p.pdf.SetXY(coord[p.Format][Title].x, coord[p.Format][Title].y)
	p.pdf.MultiCell(100, 2, Title, "", "C", false)

	p.pdf.SetFont(fontRegular, "", TitlePageInfoFontSize)

	info := map[string]string{
		Name:    fmt.Sprintf("%s %s", Name, strings.ToUpper(p.OwnerName)),
		License: fmt.Sprintf("%s %s", License, strings.ToUpper(p.LicenseNumber)),
		Address: fmt.Sprintf("%s %s", Address, strings.ToUpper(p.Address)),
	}

	for position, text := range info {
		if strings.TrimSpace(position) != strings.TrimSpace(text) {
			p.pdf.SetXY(coord[p.Format][position].x, coord[p.Format][position].y)
			p.pdf.MultiCell(160, 2, text, "", "C", false)
		}
	}
}

// printCustomTitle prints custom title page
func (p *PDFExporter) printCustomTitle() {
	// some variables and parameters
	sizes := map[string]fpdf.SizeType{
		PDFA4: {Wd: 210, Ht: 297},
		PDFA5: {Wd: 148, Ht: 210},
	}

	type pageParams struct{ x, y, w, h float64 }
	params := map[string]map[string]pageParams{
		PDFA4: {
			"P": {x: 0, y: 0, w: 210, h: 297},
			"L": {x: 0, y: -87, w: 297, h: 297},
		},
		PDFA5: {
			"P": {x: 0, y: 0, w: 148, h: 210},
			"L": {x: 0, y: -62, w: 210, h: 210},
		},
	}

	imp := gofpdi.NewImporter()

	readSeeker := io.ReadSeeker(bytes.NewReader(p.Export.CustomTitleBlob))

	// import first page and determine page sizes
	imp.ImportPageFromStream(p.pdf, &readSeeker, 1, "/MediaBox")

	pageSizes := imp.GetPageSizes()
	nrPages := len(imp.GetPageSizes())

	// add pages of the attached custom title pdf file
	for i := 1; i <= nrPages; i++ {
		tpl := imp.ImportPageFromStream(p.pdf, &readSeeker, i, "/MediaBox")

		orientation := "P"
		if pageSizes[i]["/MediaBox"]["w"] > pageSizes[i]["/MediaBox"]["h"] {
			orientation = "L"
		}

		p.pdf.AddPageFormat(orientation, sizes[p.Format])
		imp.UseImportedTemplate(p.pdf, tpl,
			params[p.Format][orientation].x, params[p.Format][orientation].y,
			params[p.Format][orientation].w, params[p.Format][orientation].h,
		)
	}
}

// isFillLine checks if the line should be filled
func (p *PDFExporter) isFillLine() bool {
	return p.rowCounter%p.Export.Fill == 0 // fill every "fill" row only
}

// setFontLogbookHeader sets font for logbook header
func (p *PDFExporter) setFontLogbookHeader() {
	p.pdf.SetFillColor(HeaderBG.r, HeaderBG.g, HeaderBG.b)
	p.pdf.SetTextColor(HeaderText.r, HeaderText.g, HeaderText.b)
	p.pdf.SetFont(fontBold, "", HeaderFontSize)
}

// setFontLogbookFooter sets font for logbook footer
func (p *PDFExporter) setFontLogbookFooter() {
	p.setFontLogbookHeader()
}

// setFontLogbookBody sets font for logbook rows
func (p *PDFExporter) setFontLogbookBody() {
	p.pdf.SetFillColor(BodyFillBG.r, BodyFillBG.g, BodyFillBG.b)
	p.pdf.SetTextColor(BodyText.r, BodyText.g, BodyText.b)
	p.pdf.SetFont(fontRegular, "", BodyFontSize)
}

// printBodyTimeCell prints time cell in the row of the logbook
func (p *PDFExporter) printBodyTimeCell(w float64, value string, fill bool) {
	if w <= 0 {
		return
	}
	p.pdf.CellFormat(w, p.Export.BodyRow, value, "1", 0, "C", fill, 0, "")
}

// printBodyTextCell prints text cell in the row of the logbook
func (p *PDFExporter) printBodyTextCell(w float64, value string, fill bool) {
	if w <= 0 {
		return
	}
	p.pdf.CellFormat(w, p.Export.BodyRow, value, "1", 0, "L", fill, 0, "")
}

// printFooterCell prints cell in the footer of the logbook
func (p *PDFExporter) printFooterCell(w float64, value string) {
	if w <= 0 {
		return
	}
	p.pdf.CellFormat(w, p.Export.FooterRow, value, "1", 0, "C", true, 0, "")
}

// printSinglePilotTime prints time cell for single pilot in the row of the logbook
func (p *PDFExporter) printSinglePilotTime(w float64, value string, fill bool) {
	if p.Export.ReplaceSPTime && value != "" {
		// set new font with symbol support
		p.pdf.SetFont(fontB612, "", BodyFontSize)
		// put check symbol
		p.printBodyTimeCell(w, CheckSymbol, fill)
		// set back the regular font
		p.pdf.SetFont(fontRegular, "", BodyFontSize)
	} else {
		p.printBodyTimeCell(w, value, fill)
	}
}

// formatTimeField formats time field in the logbook
func (p *PDFExporter) formatTimeField(minutes int) string {
	return p.formatTimeFieldOptions(minutes, false)
}
func (p *PDFExporter) formatTimeFieldTotals(minutes int) string {
	return p.formatTimeFieldOptions(minutes, true)
}
func (p *PDFExporter) formatTimeFieldOptions(minutes int, formatZero bool) string {
	if minutes < 0 {
		return ""
	}

	if minutes == 0 && !formatZero {
		return ""
	}

	if p.Export.TimeFieldsAutoFormat == 3 {
		// FAA format, decimals
		return fmt.Sprintf("%.1f", float64(minutes)/60)
	}

	hours := minutes / 60
	mins := minutes % 60

	switch p.Export.TimeFieldsAutoFormat {
	case 1:
		// Format as HH:MM
		return fmt.Sprintf("%02d:%02d", hours, mins)
	case 2, 0:
		// Format as H:MM
		// autoFormat 0 is the old setting for doing nothing,
		// but time is now stored as minutes.
		return fmt.Sprintf("%d:%02d", hours, mins)
	default:
		return fmt.Sprintf("%d:%02d", hours, mins)
	}
}

// fitRemarksText picks the largest font size in [minRemarksFontSize, BodyFontSize]
// at which value fits within the usable cell width, truncating with "..." only
// when it still overflows at minRemarksFontSize.
func (p *PDFExporter) fitRemarksText(w float64, value string) (float64, string) {
	if value == "" {
		return BodyFontSize, value
	}

	cellW := w - 2*p.pdf.GetCellMargin()
	if cellW <= 0 {
		cellW = w * 0.95
	}

	p.pdf.SetFont(fontRegular, "", BodyFontSize)
	strW := p.pdf.GetStringWidth(value)
	if strW <= cellW {
		return BodyFontSize, value
	}

	// Scale proportionally (rounded down to 0.1 pt) and verify against GetStringWidth.
	fontSize := math.Floor(BodyFontSize*(cellW/strW)*10) / 10
	if fontSize < minRemarksFontSize {
		fontSize = minRemarksFontSize
	}

	p.pdf.SetFont(fontRegular, "", fontSize)
	for fontSize > minRemarksFontSize && p.pdf.GetStringWidth(value) > cellW {
		fontSize = math.Max(minRemarksFontSize, math.Round((fontSize-0.1)*10)/10)
		p.pdf.SetFont(fontRegular, "", fontSize)
	}

	if p.pdf.GetStringWidth(value) > cellW {
		runes := []rune(value)
		for len(runes) > 3 && p.pdf.GetStringWidth(string(runes)+"...") > cellW {
			runes = runes[:len(runes)-1]
		}
		value = string(runes) + "..."
	}

	return fontSize, value
}

// printBodyRemarksCell prints remarks cell in the row of the logbook
func (p *PDFExporter) printBodyRemarksCell(w float64, value string, signature string, uuid string, fill bool) {
	if w <= 0 {
		return
	}

	fontSize, value := p.fitRemarksText(w, value)
	p.pdf.SetFont(fontRegular, "", fontSize)
	p.pdf.CellFormat(w, p.Export.BodyRow, value, "1", 0, "L", fill, 0, "")
	p.pdf.SetFont(fontRegular, "", BodyFontSize)

	if signature != "" {
		// register image
		unbased, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(signature, "data:image/png;base64,", ""))
		if err != nil {
			err = fmt.Errorf("error adding signature for the flight record %s - %s, continue without signature", uuid, err)
			return
		}

		r := bytes.NewReader(trimPNG(unbased))
		im := p.pdf.RegisterImageReader(uuid, "png", r)
		// need to scale image so it will be with to the p.Export.BodyRow height
		// and placed at the end of the cell
		scale := p.Export.BodyRow / im.Height()
		p.pdf.Image(uuid, p.pdf.GetX()-im.Width()*scale, p.pdf.GetY(),
			im.Width()*scale, p.Export.BodyRow, false, "", 0, "")
	}
}

// printFooterLeftBlock prints left block in the footer of the logbook
func (p *PDFExporter) printFooterLeftBlock(totalName string, w float64) {
	if w <= 0 {
		return
	}
	var border string
	switch totalName {
	case FooterThisPage:
		border = "LTR"
	case FooterPreviousPage:
		border = "LR"
	case FooterTotalTime:
		border = "LBR"
	}
	p.pdf.CellFormat(w, p.Export.FooterRow, "", border, 0, "", true, 0, "")
}

// printFooterSignatureBlock prints signature block in the footer of the logbook
func (p *PDFExporter) printFooterSignatureBlock(totalName string, w float64) {
	p.pdf.SetFont(fontRegular, "", SignatureFontSize)

	switch totalName {
	case FooterThisPage:
		if p.Export.IsExtended {
			// let's save the coordinates
			p.signatureBlockX, p.signatureBlockY = p.pdf.GetXY()
			// and put empty filled box
			p.pdf.CellFormat(w, p.Export.FooterRow, "", "LTR", 0, "C", true, 0, "")
		} else {
			p.pdf.CellFormat(w, p.Export.FooterRow, p.Signature, "LTR", 0, "C", true, 0, "")
		}
	case FooterPreviousPage:
		p.pdf.CellFormat(w, p.Export.FooterRow, "", "LR", 0, "", true, 0, "")

		if p.Export.IsExtended {
			// in case it's extended format, the remarks field can be too short to
			// include the signature text, especially for A4 format. In this case
			// there will be MultiCell function which support new line automatically
			x, y := p.pdf.GetXY()
			rowH := p.Export.FooterRow
			if len(p.Signature) > int(w*0.8) {
				// looks like the signature text is really too long,
				// so let's fit multiline cell into one normal footerRowHeight
				rowH = p.Export.FooterRow / 2
			}
			p.pdf.SetXY(p.signatureBlockX, p.signatureBlockY)
			p.pdf.MultiCell(w, rowH, strings.TrimRight(p.Signature, "\r\n"), "LTR", "C", true)
			p.pdf.SetXY(x, y)
			// empty tiny cell to set the footerRowHeight back
			p.pdf.CellFormat(0.01, p.Export.FooterRow, "", "", 0, "", true, 0, "")
		}
	default:
		p.pdf.CellFormat(w, p.Export.FooterRow, p.OwnerName, "LBR", 0, "C", true, 0, "")
		p.printSignature(w)
	}
}

// printSignature prints signature in the footer of the logbook
func (p *PDFExporter) printSignature(w float64) {
	if p.SignatureImage == "" {
		return
	}

	im := p.pdf.GetImageInfo("signature")
	if im == nil {
		return
	}

	maxH := p.Export.FooterRow * 3
	maxW := w

	// scale to fit height, then clamp to width to preserve aspect ratio
	scale := maxH / im.Height()
	imgW := im.Width() * scale
	imgH := maxH
	if imgW > maxW {
		scale = maxW / im.Width()
		imgW = maxW
		imgH = im.Height() * scale
	}

	x := p.pdf.GetX() - w
	topOfBlock := p.pdf.GetY() - p.Export.FooterRow*2
	y := topOfBlock + (maxH-imgH)/2 // center vertically within the 3-row block
	p.pdf.Image("signature", x, y, imgW, imgH, false, "", 0, "")
}

// printPageNumber prints page number in the footer of the logbook
func (p *PDFExporter) printPageNumber() {
	p.pdf.SetFont(fontRegular, "", PageNumberFontSize)
	p.pdf.SetY(p.pdf.GetY() + 2)
	p.pdf.MultiCell(10, 1, fmt.Sprintf("page %d", p.pageCounter), "", "L", false)
}

// checkPageBreaks checks if we need to insert a page break and a new logbook started
func (p *PDFExporter) checkPageBreaks() {
	if len(p.pageBreaks) > 0 {
		if fmt.Sprintf("%d", p.pageCounter) == p.pageBreaks[0] {
			p.titlePage()

			p.pageCounter = 0

			p.pageBreaks = append(p.pageBreaks[:0], p.pageBreaks[1:]...)
		}
	}
}

// formatLandings is a helper function and formats landings field in the logbook
func formatLandings(landing int) string {
	if landing == 0 {
		return ""
	}
	return fmt.Sprintf("%d", landing)
}

func formatDate(date string, format string) string {
	parsedDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}

	if format == "" {
		format = "DD/MM/YYYY"
	}

	layouts := map[string]string{
		"DD/MM/YYYY": "02/01/2006",
		"YYYY-MM-DD": "2006-01-02",
		"MM/DD/YYYY": "01/02/2006",
	}

	layout, ok := layouts[format]
	if !ok {
		layout = layouts["DD/MM/YYYY"]
	}

	return parsedDate.Format(layout)
}

func (p *PDFExporter) bodyCellValue(c *pdfColumn, record *models.FlightRecord) string {
	value := ""
	if c.body != nil {
		value = c.body(p, record)
	}
	if c.Field == "date" || c.Field == "sim_date" {
		value = formatDate(value, p.Export.DateFieldsFormat)
	}
	return value
}

// numberGroupWidths returns the widths of the cells in the numbering row.
// It mostly follows headerGroups, but "single pilot time" and "multi pilot time"
// share one number (column 5 in the EASA layout), and "takeoff" and "landings"
// share one number (column 8 in the EASA layout).
func (p *PDFExporter) numberGroupWidths(groups []headerGroup) []float64 {
	h := headerMap(p.Export.Headers)

	isPilotTime := func(g headerGroup) bool {
		if g.grouped {
			return g.label == h["spt"]
		}
		return len(g.cols) > 0 && g.cols[0].Field == "mcc"
	}

	isLandings := func(g headerGroup) bool {
		if g.grouped {
			clean := strings.ToLower(strings.TrimSpace(g.label))
			cleanH := strings.ToLower(strings.TrimSpace(h["landings"]))
			if clean == cleanH || clean == "landings" || clean == "landing" {
				return true
			}
		}
		for _, c := range g.cols {
			if c.Field == "land_day" || c.Field == "land_night" {
				return true
			}
		}
		return false
	}

	isTakeoff := func(g headerGroup) bool {
		return isTakeoffCategory(g.label)
	}

	isLandingOrTakeoff := func(g headerGroup) bool {
		return isLandings(g) || isTakeoff(g)
	}

	var widths []float64
	for i, g := range groups {
		if i > 0 && isPilotTime(g) && isPilotTime(groups[i-1]) {
			widths[len(widths)-1] += g.width
			continue
		}
		if i > 0 && isLandingOrTakeoff(g) && isLandingOrTakeoff(groups[i-1]) {
			widths[len(widths)-1] += g.width
			continue
		}
		widths = append(widths, g.width)
	}
	return widths
}

// footerLeftBlockCols returns how many leading columns form the empty grey block
// in the footer (Date + Departure place in the EASA layout). `lead` is the number
// of leading columns without totals; at least one of them is kept for the label.
func footerLeftBlockCols(lead int) int {
	n := 2
	if lead-1 < n {
		n = lead - 1
	}
	if n < 0 {
		n = 0
	}
	return n
}

func (p *PDFExporter) printFooterColumns(totalName string, cols []pdfColumn, total models.FlightRecord) {
	for i := 0; i < len(cols); i++ {
		c := cols[i]

		switch {
		case c.Field == "remarks":
			p.printFooterSignatureBlock(totalName, c.Width)

		case c.Field == "sim_date" && i+1 < len(cols) && cols[i+1].Field == "sim_type":
			p.printFooterCell(c.Width+cols[i+1].Width, "")
			i++ // sim_type is already included in the merged cell

		case c.total != nil:
			p.printFooterCell(c.Width, c.total(p, &total))

		default:
			p.printFooterCell(c.Width, "")
		}
	}
}
