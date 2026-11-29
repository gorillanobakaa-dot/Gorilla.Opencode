package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAScansConvertedOutputIsNotText(t *testing.T) {
	// Measured 2026-11-29: `ga md` on an image-only PDF.
	if pdfHasText("# scan.pdf\n\nPDF, 1 pages.\n\n(())\n") {
		t.Error("a scan counted as having a text layer")
	}
	if !pdfHasText("# a.pdf\n\nPDF, 2 pages.\n\nThe quarterly report for the board.\n") {
		t.Error("a PDF with a sentence counted as a scan")
	}
}

// makeScannedPDF wraps a picture of text in a one-page PDF with no text layer.
func makeScannedPDF(t *testing.T, text string) string {
	t.Helper()
	f, err := os.Open(makeTextImage(t, text))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	// RGBA first, so the JPEG always has three components.
	rgba := image.NewRGBA(img.Bounds())
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, rgba, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	draw := fmt.Sprintf("q %d 0 0 %d 0 0 cm /I Do Q", w, h)
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] /Resources << /XObject << /I 4 0 R >> >> /Contents 5 0 R >>", w, h),
		fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n%s\nendstream", w, h, jpg.Len(), jpg.String()),
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(draw), draw),
	}
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")
	var offsets []int
	for i, o := range objects {
		offsets = append(offsets, pdf.Len())
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, off := range offsets {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	p := filepath.Join(t.TempDir(), "scan.pdf")
	if err := os.WriteFile(p, pdf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestViewReadsAScannedPDF(t *testing.T) {
	if !OCRAvailable() {
		t.Skip("no OCR on this machine")
	}
	const want = "ARSENAL capabilities present"
	pdf := makeScannedPDF(t, want)
	probe, err := pdfPageImages(context.Background(), pdf, t.TempDir())
	if err != nil && strings.Contains(err.Error(), "not installed") {
		t.Skip(err)
	}
	if err != nil || len(probe) != 1 {
		t.Fatalf("pdfPageImages = %v, %v", probe, err)
	}
	input, _ := json.Marshal(ViewParams{FilePath: pdf})
	resp, err := NewViewTool(nil).Run(context.Background(), ToolCall{Name: ViewToolName, Input: string(input)})
	if err != nil || resp.IsError {
		t.Fatalf("view: %v %s", err, resp.Content)
	}
	for _, w := range append(strings.Fields(want), "--- page 1 ---") {
		if !strings.Contains(strings.ToLower(resp.Content), strings.ToLower(w)) {
			t.Errorf("view of a scanned PDF lost %q; got %q", w, resp.Content)
		}
	}
}
