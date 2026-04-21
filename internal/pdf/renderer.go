package pdf

import (
	"bytes"
	"fmt"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/B4ck01/mockpdf/internal/generator"
)

type Renderer struct{}

func NewRenderer() *Renderer {
	return &Renderer{}
}

func (r *Renderer) Render(document generator.Document) ([]byte, error) {
	if len(document.Pages) == 0 {
		return nil, fmt.Errorf("document has no pages")
	}

	pdf := fpdf.NewCustom(&fpdf.InitType{
		OrientationStr: "P",
		UnitStr:        "mm",
		Size: fpdf.SizeType{
			Wd: document.Paper.Width,
			Ht: document.Paper.Height,
		},
	})

	pdf.SetMargins(document.Layout.Margins.Left, document.Layout.Margins.Top, document.Layout.Margins.Right)
	pdf.SetAutoPageBreak(false, document.Layout.Margins.Bottom)
	pdf.SetTitle(displayTitle(document), false)
	pdf.SetSubject(fmt.Sprintf("%s synthetic document", document.Layout.DisplayName), false)
	pdf.SetAuthor("MockPDF", false)
	pdf.SetCreator("MockPDF", false)
	pdf.SetKeywords("mockpdf,synthetic,pdf,benchmark", false)
	pdf.SetCatalogSort(true)
	pdf.SetCreationDate(time.Unix(0, 0).UTC())
	pdf.SetCompression(false)

	pageCount := len(document.Pages)
	for _, page := range document.Pages {
		pdf.AddPage()
		r.renderHeader(pdf, document, page)
		r.renderFooter(pdf, document, page, pageCount)
		r.renderBody(pdf, document, page)
	}

	var buffer bytes.Buffer
	if err := pdf.Output(&buffer); err != nil {
		return nil, fmt.Errorf("render pdf: %w", err)
	}

	return buffer.Bytes(), nil
}

func (r *Renderer) renderHeader(pdf *fpdf.Fpdf, document generator.Document, page generator.Page) {
	if page.Header == "" {
		return
	}

	layout := document.Layout
	lineY := layout.Margins.Top - 1.8
	textY := layout.Margins.Top - 7

	pdf.SetDrawColor(190, 190, 190)
	pdf.Line(layout.Margins.Left, lineY, document.Paper.Width-layout.Margins.Right, lineY)

	pdf.SetTextColor(70, 70, 70)
	pdf.SetFont(layout.HeaderFont, "B", layout.HeaderSize)
	pdf.SetXY(layout.Margins.Left, textY)
	pdf.CellFormat(document.Paper.Width-layout.Margins.Left-layout.Margins.Right, 4.5, page.Header, "", 0, "L", false, 0, "")
}

func (r *Renderer) renderFooter(pdf *fpdf.Fpdf, document generator.Document, page generator.Page, pageCount int) {
	if page.Footer == "" && !document.PageNumbers {
		return
	}

	layout := document.Layout
	lineY := document.Paper.Height - layout.Margins.Bottom + 2
	textY := document.Paper.Height - layout.Margins.Bottom + 4
	width := document.Paper.Width - layout.Margins.Left - layout.Margins.Right

	pdf.SetDrawColor(190, 190, 190)
	pdf.Line(layout.Margins.Left, lineY, document.Paper.Width-layout.Margins.Right, lineY)

	pdf.SetTextColor(90, 90, 90)
	pdf.SetFont(layout.FooterFont, "", layout.FooterSize)
	pdf.SetXY(layout.Margins.Left, textY)
	if page.Footer != "" {
		pdf.CellFormat(width, 4, page.Footer, "", 0, "L", false, 0, "")
	}

	if document.PageNumbers {
		pdf.SetXY(layout.Margins.Left, textY)
		pdf.CellFormat(width, 4, fmt.Sprintf("Page %d of %d", page.Number, pageCount), "", 0, "R", false, 0, "")
	}
}

func (r *Renderer) renderBody(pdf *fpdf.Fpdf, document generator.Document, page generator.Page) {
	layout := document.Layout
	bodyWidth := document.Paper.Width - layout.Margins.Left - layout.Margins.Right
	bodyTop := layout.Margins.Top
	if page.Header != "" {
		bodyTop += layout.HeaderSpace
	}

	bodyBottom := document.Paper.Height - layout.Margins.Bottom
	if page.Footer != "" || document.PageNumbers {
		bodyBottom -= layout.FooterSpace
	}

	currentY := bodyTop
	if page.Title != "" {
		pdf.SetTextColor(20, 20, 20)
		pdf.SetFont(layout.TitleFont, "B", layout.TitleSize)
		pdf.SetXY(layout.Margins.Left, currentY)
		pdf.MultiCell(bodyWidth, layout.LineHeight+1.2, page.Title, "", "L", false)
		currentY = pdf.GetY() + layout.TitleSpacing
	}

	pdf.SetTextColor(30, 30, 30)
	pdf.SetFont(layout.BodyFont, "", layout.BodySize)

	for index, paragraph := range page.Paragraphs {
		lines := pdf.SplitText(paragraph, bodyWidth)
		requiredHeight := float64(len(lines)) * layout.LineHeight
		if index < len(page.Paragraphs)-1 {
			requiredHeight += layout.ParagraphSpacing
		}

		if currentY+requiredHeight > bodyBottom {
			break
		}

		pdf.SetXY(layout.Margins.Left, currentY)
		pdf.MultiCell(bodyWidth, layout.LineHeight, paragraph, "", "J", false)
		currentY = pdf.GetY() + layout.ParagraphSpacing
	}
}

func displayTitle(document generator.Document) string {
	if document.Title != "" {
		return document.Title
	}

	return fmt.Sprintf("MockPDF %s", document.Layout.DisplayName)
}
