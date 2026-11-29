// GORILLA FIX (2026-11-29, request row 25): a scanned PDF reads like an image.
//
// A scan has no text layer, so `ga md` answered "PDF, 1 pages. (())" and view
// passed that on as the file's content. The pages are now rendered to PNG on
// this machine (pdftoppm, or the PDF engine built into Windows) and read by the
// same OCR as screenshots. Nothing leaves the machine; the page pictures go to
// a temporary folder that is removed before the answer.

package tools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

const (
	// maxPDFPages bounds the time one view can take; each page is a render
	// plus an OCR run.
	maxPDFPages = 10
	// maxPDFSize: scans are pictures and pass MaxReadSize after a few pages.
	// What reaches the conversation is capped separately.
	maxPDFSize = 50 * 1024 * 1024
)

var pdfPageCountLine = regexp.MustCompile(`^PDF, \d+ pages?\.$`)

// pdfHasText reports whether `ga md` output holds words from the document, not
// only its own title and page count.
func pdfHasText(md string) bool {
	n := 0
	for i, line := range strings.Split(md, "\n") {
		line = strings.TrimSpace(line)
		if (i == 0 && strings.HasPrefix(line, "# ")) || pdfPageCountLine.MatchString(line) {
			continue
		}
		for _, r := range line {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				n++
			}
		}
	}
	return n >= 20
}

// pdfPageImages renders the first pages of a PDF into dir, in page order.
func pdfPageImages(ctx context.Context, path, dir string) ([]string, error) {
	runCtx, cancel := context.WithTimeout(ctx, ocrTimeout)
	defer cancel()
	// One page past the cap, so the answer can say there are more.
	last := fmt.Sprint(maxPDFPages + 1)
	if bin, err := exec.LookPath("pdftoppm"); err == nil {
		cmd := exec.CommandContext(runCtx, bin, "-png", "-r", "150", "-l", last, path, filepath.Join(dir, "page"))
		hideConsole(cmd)
		if out, err := cmd.CombinedOutput(); err != nil {
			return nil, fmt.Errorf("pdftoppm failed: %s", firstLine(firstNonEmpty(strings.TrimSpace(string(out)), err.Error())))
		}
	} else if err := windowsRenderPDF(runCtx, path, dir, maxPDFPages+1); err != nil {
		return nil, err
	}
	// Both renderers zero-pad to one width, and Glob sorts.
	pages, err := filepath.Glob(filepath.Join(dir, "page*.png"))
	if err == nil && len(pages) == 0 {
		err = errors.New("no page could be rendered")
	}
	return pages, err
}

// ocrPDF reads the words off the first pages of a PDF.
func ocrPDF(ctx context.Context, path string) (OCRResult, error) {
	if !OCRAvailable() {
		return OCRResult{}, errors.New("this machine has no OCR (run /doctor for what to install)")
	}
	dir, err := os.MkdirTemp("", "gorilla-pdf-ocr-")
	if err != nil {
		return OCRResult{}, err
	}
	defer os.RemoveAll(dir)
	pages, err := pdfPageImages(ctx, path, dir)
	if err != nil {
		return OCRResult{}, err
	}
	more := len(pages) > maxPDFPages
	if more {
		pages = pages[:maxPDFPages]
	}
	var text strings.Builder
	engine, found := "", false
	for i, page := range pages {
		res, err := OCRImage(ctx, page)
		if err != nil {
			return OCRResult{}, fmt.Errorf("page %d: %w", i+1, err)
		}
		engine = res.Engine
		found = found || !res.Empty
		fmt.Fprintf(&text, "--- page %d ---\n%s\n", i+1, res.Text)
		if text.Len() > maxOCRChars {
			break
		}
	}
	if more {
		fmt.Fprintf(&text, "[only the first %d pages were read]\n", maxPDFPages)
	}
	res := capOCR(strings.TrimSpace(text.String()), engine)
	res.Empty = !found
	return res, nil
}

// viewPDF answers view for a PDF: its text layer when it has one, OCR of its
// pages when it does not. ok=false leaves the file to the binary refusal.
func viewPDF(ctx context.Context, path string) (ToolResponse, bool) {
	md, converted := gaConvert(ctx, path)
	if converted && pdfHasText(md) {
		return convertedResponse(md), true
	}
	res, err := ocrPDF(ctx, path)
	switch {
	case err != nil && converted:
		return NewTextResponse(fmt.Sprintf("No text layer was found in %s (it may be a scan) and OCR could not read it: %v",
			path, err)), true
	case err != nil:
		return NewTextErrorResponse(fmt.Sprintf("Could not read text out of %s (PDF): %v", path, err)), true
	case res.Empty:
		return NewTextResponse(fmt.Sprintf("No text found in %s (PDF). It has no readable text layer and OCR of its pages found no words.", path)), true
	}
	recordFileRead(path)
	return WithResponseMetadata(
		NewTextResponse(ocrHeader(path, res)+"\n<image_text>\n"+res.Text+"\n</image_text>\n"),
		ViewResponseMetadata{FilePath: path},
	), true
}
