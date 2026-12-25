package certpdf

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"floway-backend/internal/model"
)

// EditorLine is a baseline and measured glyph width in the original design
// pixels. The exact same line is consumed by the PDF renderer and browser.
type EditorLine struct {
	Text  string  `json:"text"`
	Font  string  `json:"font"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Size  float64 `json:"size"`
	Width float64 `json:"width"`
}

type EditorRegion struct {
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	W          float64 `json:"w"`
	H          float64 `json:"h"`
	MaxSize    float64 `json:"maxSize"`
	Font       string  `json:"font"`
	SingleLine bool    `json:"singleLine"`
}

type EditorBlock struct {
	Key      string       `json:"key"`
	Region   EditorRegion `json:"region"`
	X        float64      `json:"x"`
	Y        float64      `json:"y"`
	W        float64      `json:"w"`
	H        float64      `json:"h"`
	Size     float64      `json:"size"`
	Lines    []EditorLine `json:"lines"`
	Overflow bool         `json:"overflow"`
}

type EditorLayout struct {
	Blocks   []EditorBlock `json:"blocks"`
	Overflow bool          `json:"overflow"`
}

type EditorQR struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Size float64 `json:"size"`
	Src  string  `json:"src"`
}

type EditorFont struct {
	Ascent  float64            `json:"ascent"`
	Descent float64            `json:"descent"`
	Widths  map[string]float64 `json:"widths"`
}

type EditorSpec struct {
	Width   float64                     `json:"width"`
	Height  float64                     `json:"height"`
	Fixed   []EditorLine                `json:"fixed"`
	Regions map[string]EditorRegion     `json:"regions"`
	Fonts   map[string]EditorFont       `json:"fonts"`
	QR      []EditorQR                  `json:"qr"`
	Default model.GiftCertificateLayout `json:"default"`
}

func FormatDate(t time.Time) string {
	months := [...]string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"}
	return fmt.Sprintf("%d %s %d", t.Day(), months[t.Month()-1], t.Year())
}

func editorPDF() *fpdf.Fpdf {
	pdf := fpdf.NewCustom(&fpdf.InitType{
		UnitStr: "pt",
		Size:    fpdf.SizeType{Wd: pt(pageWidth), Ht: pt(pageHeight)},
	})
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddUTF8FontFromBytes(fontDisplay, "", soyuzGroteskBoldTTF)
	pdf.AddUTF8FontFromBytes(fontBody, "", nonBureauMediumTTF)
	pdf.SetFont(fontDisplay, "", 12)
	pdf.AddPage()
	return pdf
}

func editorWidth(pdf *fpdf.Fpdf, family, text string, size float64) float64 {
	pdf.SetFont(family, "", pt(size))
	return pdf.GetStringWidth(text) / pxToPt
}

func editorLine(pdf *fpdf.Fpdf, family, text string, x, y, size float64) EditorLine {
	return EditorLine{Text: text, Font: family, X: x, Y: y, Size: size, Width: editorWidth(pdf, family, text, size)}
}

// Geometry is computed once from the brand fonts. Only text inside its own
// region can change; QR codes, title and contacts never depend on input.
func editorGeometry(pdf *fpdf.Fpdf) EditorSpec {
	spec := EditorSpec{
		Width: pageWidth, Height: pageHeight,
		Regions: make(map[string]EditorRegion),
		Default: model.DefaultGiftCertificateLayout(),
	}
	fl := &flow{pdf: pdf}
	fl.advance(topMargin)
	heading := editorLine(pdf, fontDisplay, "школа фловей", 0, fl.place(fontDisplay, headingFontSize), headingFontSize)
	heading.X = marginRight - heading.Width
	spec.Fixed = append(spec.Fixed, heading)
	fl.advance(headingToTitleGap)
	for i, title := range []string{"подарочный", "сертификат"} {
		if i > 0 {
			fl.advance(titleLineGap)
		}
		size := fitFontSizeToWidth(pdf, fontDisplay, title, textWidth)
		spec.Fixed = append(spec.Fixed, editorLine(pdf, fontDisplay, title, marginLeft, fl.place(fontDisplay, size), size))
	}
	fl.advance(75)
	dateY := fl.y
	dateH := 78.0
	spec.Regions["number"] = EditorRegion{X: marginLeft, Y: dateY, W: 340, H: dateH, MaxSize: numberDateFontSize, Font: fontBody, SingleLine: true}
	spec.Regions["date"] = EditorRegion{X: marginLeft + 360, Y: dateY, W: textWidth - 360, H: dateH, MaxSize: numberDateFontSize, Font: fontBody, SingleLine: true}

	colWidth := (textWidth - 2*columnGutter) / 3
	linkSize := fitFontSizeToWidth(pdf, fontBody, telegramContact, colWidth*linkFontSizeInset)
	lAscent, lDescent := fontMetrics(pdf, fontBody, linkSize)
	linkBaseline := pageHeight - bottomMargin - lDescent
	qrTop := linkBaseline - lAscent - qrToLinkGap - colWidth
	col2X := marginLeft + colWidth + columnGutter
	spec.QR = []EditorQR{{X: marginLeft, Y: qrTop, Size: colWidth}, {X: col2X, Y: qrTop, Size: colWidth}}
	phone := editorLine(pdf, fontBody, phoneContact, 0, linkBaseline, linkSize)
	phone.X = marginRight - phone.Width
	spec.Fixed = append(spec.Fixed,
		editorLine(pdf, fontBody, telegramContact, marginLeft, linkBaseline, linkSize),
		editorLine(pdf, fontBody, websiteContact, col2X, linkBaseline, linkSize),
		phone,
	)

	top := dateY + dateH + 55
	bottom := qrTop - 48
	gap := 14.0
	available := bottom - top - 2*gap
	labelH, valueH := available*0.28, available*0.38
	spec.Regions["kind"] = EditorRegion{X: marginLeft, Y: top, W: textWidth, H: labelH, MaxSize: purposeMaxFontSize, Font: fontDisplay}
	spec.Regions["value"] = EditorRegion{X: marginLeft, Y: top + labelH + gap, W: textWidth, H: valueH, MaxSize: purposeMaxFontSize, Font: fontDisplay}
	spec.Regions["recipient"] = EditorRegion{X: marginLeft, Y: top + labelH + valueH + 2*gap, W: textWidth, H: available - labelH - valueH, MaxSize: 104, Font: fontBody}
	return spec
}

// GetEditorSpec provides the fixed geometry, actual QR artwork and glyph
// metrics for immediate browser-side layout. No certificate is issued.
func GetEditorSpec() (EditorSpec, error) {
	pdf := editorPDF()
	spec := editorGeometry(pdf)
	spec.Fonts = make(map[string]EditorFont)
	for _, family := range []string{fontDisplay, fontBody} {
		a, d := fontMetrics(pdf, family, 1)
		metrics := EditorFont{Ascent: a, Descent: d, Widths: make(map[string]float64)}
		for _, span := range [][2]rune{{32, 126}, {160, 591}, {0x400, 0x52f}, {0x2000, 0x206f}, {0x20a0, 0x20cf}} {
			for r := span[0]; r <= span[1]; r++ {
				ch := string(r)
				metrics.Widths[ch] = editorWidth(pdf, family, ch, 100) / 100
			}
		}
		spec.Fonts[family] = metrics
	}
	for i, url := range []string{telegramURL, websiteURL} {
		data, err := qrPNG(url)
		if err != nil {
			return EditorSpec{}, err
		}
		spec.QR[i].Src = "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	}
	return spec, pdf.Error()
}

// wrapEditorText preserves explicit line breaks, wraps words, and splits a
// single overlong word by rune. Each measured line is checked independently.
func wrapEditorText(text string, width float64, measure func(string) float64, singleLine bool) []string {
	if singleLine {
		return []string{strings.Join(strings.Fields(text), " ")}
	}
	var lines []string
	for _, paragraph := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		line := ""
		for _, word := range strings.Fields(paragraph) {
			candidate := word
			if line != "" {
				candidate = line + " " + word
			}
			if measure(candidate) <= width {
				line = candidate
				continue
			}
			if line != "" {
				lines = append(lines, line)
				line = ""
			}
			for _, r := range word {
				if line != "" && measure(line+string(r)) > width {
					lines = append(lines, line)
					line = ""
				}
				line += string(r)
			}
		}
		lines = append(lines, line)
	}
	return lines
}

func fitEditorBlock(pdf *fpdf.Fpdf, key, text string, region EditorRegion, settings model.CertificateTextBlock) EditorBlock {
	size := math.Max(24, math.Floor(region.MaxSize*float64(settings.Scale)/100))
	var lines []string
	var w, h, ascent, lineHeight float64
	for {
		measure := func(s string) float64 { return editorWidth(pdf, region.Font, s, size) }
		lines = wrapEditorText(text, region.W, measure, region.SingleLine)
		ascent, lineHeight = fontMetrics(pdf, region.Font, size)
		lineHeight += ascent
		w = 0
		for _, line := range lines {
			w = math.Max(w, measure(line))
		}
		h = float64(len(lines)) * lineHeight
		if (w <= region.W+0.001 && h <= region.H+0.001) || size <= 24 {
			break
		}
		size--
	}
	x := region.X + math.Max(0, region.W-w)*float64(settings.X)/1000
	y := region.Y + math.Max(0, region.H-h)*float64(settings.Y)/1000
	block := EditorBlock{
		Key: key, Region: region, X: x, Y: y, W: w, H: h, Size: size,
		Overflow: w > region.W+0.001 || h > region.H+0.001,
		Lines:    make([]EditorLine, 0, len(lines)),
	}
	for i, line := range lines {
		block.Lines = append(block.Lines, editorLine(pdf, region.Font, line, x, y+ascent+float64(i)*lineHeight, size))
	}
	return block
}

func buildEditorLayout(pdf *fpdf.Fpdf, spec EditorSpec, cert model.GiftCertificate, dateLabel string) EditorLayout {
	number := cert.Number
	if number == "" {
		number = "#00000000"
	}
	kindRegion := spec.Regions["kind"]
	if cert.Kind == model.GiftCertificateKindAnyMasterclass {
		valueRegion := spec.Regions["value"]
		kindRegion.H = valueRegion.Y + valueRegion.H - kindRegion.Y
	}
	kindLabel := kindPurposeLabel[cert.Kind]
	result := EditorLayout{}
	add := func(key, text string, region EditorRegion, settings model.CertificateTextBlock) {
		block := fitEditorBlock(pdf, key, text, region, settings)
		result.Overflow = result.Overflow || block.Overflow
		result.Blocks = append(result.Blocks, block)
	}
	add("number", number, spec.Regions["number"], cert.Layout.Number)
	add("date", dateLabel, spec.Regions["date"], cert.Layout.Date)
	add("kind", kindLabel, kindRegion, cert.Layout.Kind)
	if cert.Kind != model.GiftCertificateKindAnyMasterclass {
		add("value", purposeValueText(cert.Kind, cert.Value), spec.Regions["value"], cert.Layout.Value)
	}
	add("recipient", cert.Recipient, spec.Regions["recipient"], cert.Layout.Recipient)
	return result
}

// BuildEditorLayout is also used by the API to confirm the live preview.
func BuildEditorLayout(cert model.GiftCertificate, dateLabel string) (EditorLayout, error) {
	if cert.Layout.Version != 1 || !cert.Layout.Valid() {
		return EditorLayout{}, errors.New("invalid editor layout")
	}
	pdf := editorPDF()
	result := buildEditorLayout(pdf, editorGeometry(pdf), cert, dateLabel)
	return result, pdf.Error()
}

func renderEditor(cert model.GiftCertificate, dateLabel string, preview bool) ([]byte, error) {
	pdf := editorPDF()
	spec := editorGeometry(pdf)
	layout := buildEditorLayout(pdf, spec, cert, dateLabel)
	if layout.Overflow {
		return nil, errors.New("certificate text does not fit")
	}
	pdf.SetFillColor(bgR, bgG, bgB)
	pdf.Rect(0, 0, pt(pageWidth), pt(pageHeight), "F")
	pdf.RegisterImageOptionsReader("background", fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(backgroundPNG))
	pdf.ImageOptions("background", 0, 0, pt(pageWidth), pt(pageHeight), false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
	pdf.SetTextColor(inkR, inkG, inkB)
	draw := func(line EditorLine) {
		drawText(pdf, line.Font, line.X, line.Y, line.Size, line.Text)
	}
	for _, line := range spec.Fixed {
		draw(line)
	}
	for _, block := range layout.Blocks {
		if preview && block.Key == "number" && cert.Number == "" {
			continue
		}
		for _, line := range block.Lines {
			draw(line)
		}
	}
	if err := drawQRCodes(pdf, spec.QR[0].X, spec.QR[1].X, spec.QR[0].Y, spec.QR[0].Size); err != nil {
		return nil, err
	}
	if preview {
		const watermark = "ПРЕВЬЮ"
		size := fitFontSizeToWidth(pdf, fontBody, watermark, textWidth)
		pdf.SetAlpha(0.35, "Normal")
		pdf.TransformBegin()
		pdf.TransformRotate(35, pt(pageWidth/2), pt(pageHeight/2))
		drawText(pdf, fontBody, marginLeft, pageHeight/2, size, watermark)
		pdf.TransformEnd()
		pdf.SetAlpha(1, "Normal")
	}
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
