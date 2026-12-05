package render

import (
	"image/color"
	"math"
	"strings"

	"github.com/fogleman/gg"
	"github.com/withcoresystem/sld/pkg/label"
	"golang.org/x/image/font"
	"golang.org/x/text/unicode/norm"
)

type richWord struct {
	text      string
	face      font.Face
	color     color.Color
	sizePx    float64
	sub       bool
	sup       bool
	underline bool
	strike    bool
	highlight color.Color
	width     float64
}

func drawRichText(dc *gg.Context, el label.Element, x, y, w, h, pxPerMM float64) error {
	basePt := el.Style.FontSizePt
	if basePt <= 0 {
		basePt = 10
	}
	baseColor := parseColor(el.Style.Color)
	if baseColor == nil {
		baseColor = color.Black
	}
	family := el.Style.FontFamily
	bold := el.Style.Bold
	if family == "" {
		family = "Noto Sans"
	}

	lines := [][]richWord{{}}
	lineWidths := []float64{0}
	currentWidth := 0.0
	maxSize := basePt / 72 * (pxPerMM * 25.4)

	addWord := func(word richWord, forceNewline bool) {
		if word.text == "\n" {
			lines = append(lines, []richWord{})
			lineWidths = append(lineWidths, 0)
			currentWidth = 0
			return
		}
		if word.text == "" {
			return
		}
		if forceNewline || (currentWidth+word.width > w && len(lines[len(lines)-1]) > 0) {
			lines = append(lines, []richWord{})
			lineWidths = append(lineWidths, 0)
			currentWidth = 0
			if strings.TrimSpace(word.text) == "" {
				return
			}
		}
		idx := len(lines) - 1
		lines[idx] = append(lines[idx], word)
		lineWidths[idx] += word.width
		currentWidth += word.width
	}

	runUnderline := el.Style.Underline
	runStrike := el.Style.Strikethrough
	runHighlight := parseColor(el.Style.Highlight)
	for _, run := range el.Runs {
		sizePt := run.FontSizePt
		if sizePt <= 0 {
			sizePt = basePt
		}
		runFamily := run.FontFamily
		if runFamily == "" {
			runFamily = family
		}
		runBold := run.Bold || bold
		runItalic := run.Italic
		script := run.Subscript || run.Superscript
		if script {
			sizePt *= 0.68
		}
		sizePx := sizePt / 72 * (pxPerMM * 25.4)
		maxSize = math.Max(maxSize, sizePx)
		face, err := fontFaceForText(runFamily, runBold, runItalic, sizePx, run.Text)
		if err != nil {
			return err
		}
		c := parseColor(run.Color)
		if c == nil {
			c = baseColor
		}
		underline := run.Underline || runUnderline
		strike := run.Strikethrough || runStrike
		highlight := parseColor(run.Highlight)
		if highlight == nil {
			highlight = runHighlight
		}
		dc.SetFontFace(face)
		text := norm.NFC.String(run.Text)
		for _, line := range strings.SplitAfter(text, "\n") {
			if line == "" {
				continue
			}
			if strings.HasSuffix(line, "\n") {
				line = strings.TrimSuffix(line, "\n")
				if line != "" {
					for _, token := range splitTokens(line) {
						wordW, _ := dc.MeasureString(token)
						addWord(richWord{text: token, face: face, color: c, sizePx: sizePx, sub: run.Subscript, sup: run.Superscript, underline: underline, strike: strike, highlight: highlight, width: wordW}, false)
					}
				}
				addWord(richWord{text: "\n"}, true)
				continue
			}
			for _, token := range splitTokens(line) {
				wordW, _ := dc.MeasureString(token)
				addWord(richWord{text: token, face: face, color: c, sizePx: sizePx, sub: run.Subscript, sup: run.Superscript, underline: underline, strike: strike, highlight: highlight, width: wordW}, false)
			}
		}
	}

	spacing := el.Style.LineSpacing
	if spacing <= 0 {
		spacing = 1
	}
	lineHeight := maxSize * 1.25 * spacing
	totalH := float64(len(lines)) * lineHeight
	ty := y
	switch el.Style.VerticalAlign {
	case "middle":
		ty = y + (h-totalH)/2
	case "bottom":
		ty = y + h - totalH
	}

	for i, line := range lines {
		cx := x
		if el.Style.Align == "center" {
			cx = x + (w-lineWidths[i])/2
		} else if el.Style.Align == "right" {
			cx = x + w - lineWidths[i]
		}
		baseline := ty + maxSize
		for _, word := range line {
			by := baseline
			if word.sup {
				by -= word.sizePx * 0.38
			} else if word.sub {
				by += word.sizePx * 0.22
			}
			if word.highlight != nil {
				dc.SetColor(word.highlight)
				dc.DrawRectangle(cx, by-word.sizePx*0.82, word.width, word.sizePx*1.05)
				dc.Fill()
			}
			dc.SetFontFace(word.face)
			dc.SetColor(word.color)
			dc.DrawString(word.text, cx, by)
			if word.underline {
				dc.SetLineWidth(math.Max(1, word.sizePx*0.055))
				dc.MoveTo(cx, by+word.sizePx*0.12)
				dc.LineTo(cx+word.width, by+word.sizePx*0.12)
				dc.Stroke()
			}
			if word.strike {
				dc.SetLineWidth(math.Max(1, word.sizePx*0.055))
				dc.MoveTo(cx, by-word.sizePx*0.3)
				dc.LineTo(cx+word.width, by-word.sizePx*0.3)
				dc.Stroke()
			}
			cx += word.width
		}
		ty += lineHeight
	}
	return nil
}

func splitTokens(text string) []string {
	if text == "" {
		return nil
	}
	var out []string
	var b strings.Builder
	for _, r := range text {
		if r == ' ' || r == '\t' {
			if b.Len() > 0 {
				out = append(out, b.String())
				b.Reset()
			}
			out = append(out, string(r))
		} else {
			b.WriteRune(r)
		}
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}
