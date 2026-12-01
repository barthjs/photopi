package printer

import (
	"bytes"
	"errors"
	"fmt"
	"image/jpeg"
	"strings"
)

// PDFFromJPEGs embeds JPEG images as the pages of a minimal PDF, each filling a page with the physical size of the paper.
func PDFFromJPEGs(pages [][]byte, widthMM, heightMM float64) ([]byte, error) {
	if len(pages) == 0 {
		return nil, errors.New("printer: no page to print")
	}

	pageWidthPt := widthMM / mmPerInch * ptPerInch
	pageHeightPt := heightMM / mmPerInch * ptPerInch

	// The PDF is built by hand, since full-page JPEG images need only a small, fixed structure.
	// Objects: 1 catalog, 2 page tree, 3 the content stream all pages share,
	// then a page object and its image for every page.
	const firstPageObject = 4
	kids := make([]string, 0, len(pages))
	for i := range pages {
		kids = append(kids, fmt.Sprintf("%d 0 R", firstPageObject+2*i))
	}

	var buf bytes.Buffer
	_, _ = buf.WriteString("%PDF-1.4\n")

	var offsets []int
	startObject := func() int {
		offsets = append(offsets, buf.Len())
		return len(offsets)
	}
	writeObject := func(body string) {
		number := startObject()
		_, _ = fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", number, body)
	}

	writeObject("<< /Type /Catalog /Pages 2 0 R >>")
	writeObject(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pages)))
	content := fmt.Sprintf("q %.2f 0 0 %.2f 0 0 cm /Im0 Do Q", pageWidthPt, pageHeightPt)
	writeObject(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))

	for i, page := range pages {
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(page))
		if err != nil {
			return nil, fmt.Errorf("printer: decoding JPEG header of page %d: %w", i, err)
		}

		imageObject := firstPageObject + 2*i + 1
		writeObject(fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /XObject << /Im0 %d 0 R >> >> /Contents 3 0 R >>",
			pageWidthPt,
			pageHeightPt,
			imageObject,
		))

		number := startObject()
		_, _ = fmt.Fprintf(
			&buf,
			"%d 0 obj\n<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n",
			number,
			cfg.Width,
			cfg.Height,
			len(page),
		)
		_, _ = buf.Write(page)
		_, _ = buf.WriteString("\nendstream\nendobj\n")
	}

	xrefOffset := buf.Len()
	_, _ = fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, off := range offsets {
		_, _ = fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	_, _ = fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF", len(offsets)+1, xrefOffset)

	return buf.Bytes(), nil
}
